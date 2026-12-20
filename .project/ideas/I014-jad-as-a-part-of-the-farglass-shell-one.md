---
id: I014
title: jad as a part of the farglass shell: one login, and its pages as shell windows
status: open
tags: [jad, farglass, shell]
promoted_to:
---

## Idea
jad has its own web interface on a loopback port, with its own login through PAM.
On glasshouse, a user logs in one time, in farglass, and farglass logs the user in to jad.
The pages of jad show as windows of the shell: the repos, the editor, the terminals, and the requests for grants.
jad keeps its own interface code.
The requests of jad and of the app service show in one place, because the hub holds all grants (ADR-006).

## Why
The user wants jad as the editor and the development environment of the desktop.
Without this work, jad is a second web site on the machine with a second login.
farglass isolates its origin, thus a page of jad in a frame of the shell needs a spike.
