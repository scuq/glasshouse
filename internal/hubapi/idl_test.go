package hubapi

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The test compares the interface description with the Go code: each method
// has a handler and Go types with the same fields, and each type and error
// of the description has a Go type with the same fields.

type idlDecl struct {
	kind, name string
	in, out    map[string]string
}

var declRE = regexp.MustCompile(`(?s)\b(type|method|error)\s+(\w+)\s*\(([^()]*)\)(?:\s*->\s*\(([^()]*)\))?`)

func parseIDL(t *testing.T, src string) (string, []idlDecl) {
	t.Helper()
	var lines []string
	for l := range strings.SplitSeq(src, "\n") {
		if i := strings.IndexByte(l, '#'); i >= 0 {
			l = l[:i]
		}
		lines = append(lines, l)
	}
	text := strings.Join(lines, "\n")
	m := regexp.MustCompile(`\binterface\s+([\w.]+)`).FindStringSubmatch(text)
	if m == nil {
		t.Fatal("the description has no interface line")
	}
	var decls []idlDecl
	for _, d := range declRE.FindAllStringSubmatch(text, -1) {
		decls = append(decls, idlDecl{kind: d[1], name: d[2], in: fields(t, d[3]), out: fields(t, d[4])})
	}
	return m[1], decls
}

func fields(t *testing.T, s string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for f := range strings.SplitSeq(s, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		name, typ, ok := strings.Cut(f, ":")
		if !ok {
			t.Fatalf("field %q has no type", f)
		}
		out[strings.TrimSpace(name)] = strings.TrimSpace(typ)
	}
	return out
}

// idlType gives the Varlink type of a Go type. A pointer or a field with
// omitempty is optional.
func idlType(t reflect.Type, optional bool) string {
	if t.Kind() == reflect.Pointer {
		return "?" + idlType(t.Elem(), false)
	}
	prefix := ""
	if optional {
		prefix = "?"
	}
	switch t.Kind() {
	case reflect.String:
		return prefix + "string"
	case reflect.Bool:
		return prefix + "bool"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return prefix + "int"
	case reflect.Float32, reflect.Float64:
		return prefix + "float"
	case reflect.Slice:
		return prefix + "[]" + idlType(t.Elem(), false)
	case reflect.Struct:
		return prefix + t.Name()
	}
	return "unknown " + t.String()
}

func goFields(t reflect.Type) map[string]string {
	out := map[string]string{}
	for f := range t.Fields() {
		tag := f.Tag.Get("json")
		name, opts, _ := strings.Cut(tag, ",")
		out[name] = idlType(f.Type, strings.Contains(opts, "omitempty"))
	}
	return out
}

func TestDescriptionMatchesCode(t *testing.T) {
	name, decls := parseIDL(t, Description)
	if name != Name {
		t.Fatalf("interface %s, want %s", name, Name)
	}
	types := map[string]reflect.Type{
		"Subject": reflect.TypeFor[Subject](),
		"Event":   reflect.TypeFor[Event](),
	}
	methods := map[string][2]reflect.Type{
		"Caller":   {reflect.TypeFor[CallerIn](), reflect.TypeFor[CallerOut]()},
		"Subjects": {reflect.TypeFor[SubjectsIn](), reflect.TypeFor[SubjectsOut]()},
		"Events":   {reflect.TypeFor[EventsIn](), reflect.TypeFor[EventsOut]()},
		"Mode":     {reflect.TypeFor[ModeIn](), reflect.TypeFor[ModeOut]()},
		"Stats":    {reflect.TypeFor[StatsIn](), reflect.TypeFor[StatsOut]()},
	}
	errs := map[string]reflect.Type{
		"PermissionDenied": reflect.TypeFor[PermissionDeniedError](),
		"ModeUnavailable":  reflect.TypeFor[ModeUnavailableError](),
	}
	handlers := (&Hub{}).Methods()

	var seenMethods []string
	for _, d := range decls {
		switch d.kind {
		case "type":
			gt, ok := types[d.name]
			if !ok {
				t.Errorf("type %s has no Go type", d.name)
				continue
			}
			if got := goFields(gt); !reflect.DeepEqual(got, d.in) {
				t.Errorf("type %s: Go fields %v, description %v", d.name, got, d.in)
			}
			delete(types, d.name)
		case "method":
			seenMethods = append(seenMethods, d.name)
			gt, ok := methods[d.name]
			if !ok {
				t.Errorf("method %s has no Go types", d.name)
				continue
			}
			if _, ok := handlers[d.name]; !ok {
				t.Errorf("method %s has no handler", d.name)
			}
			if got := goFields(gt[0]); !reflect.DeepEqual(got, d.in) {
				t.Errorf("method %s parameters: Go %v, description %v", d.name, got, d.in)
			}
			if got := goFields(gt[1]); !reflect.DeepEqual(got, d.out) {
				t.Errorf("method %s reply: Go %v, description %v", d.name, got, d.out)
			}
			delete(methods, d.name)
		case "error":
			gt, ok := errs[d.name]
			if !ok {
				t.Errorf("error %s has no Go type", d.name)
				continue
			}
			if got := goFields(gt); !reflect.DeepEqual(got, d.in) {
				t.Errorf("error %s: Go fields %v, description %v", d.name, got, d.in)
			}
			delete(errs, d.name)
		}
	}
	for n := range types {
		t.Errorf("Go type %s is not in the description", n)
	}
	for n := range methods {
		t.Errorf("method %s is not in the description", n)
	}
	for n := range errs {
		t.Errorf("error %s is not in the description", n)
	}
	for n := range handlers {
		if !slices.Contains(seenMethods, n) {
			t.Errorf("handler %s is not in the description", n)
		}
	}
}
