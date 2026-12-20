---
id: ADR-011
title: An app is a recipe that the app service builds and runs as a container
status: superseded
date: 2026-12-19
tags: [apps, storage, security]
superseded_by: ADR-016
files: []
---

## Context
The root is read-only, thus apt does not work on a machine that runs (ADR-002).
ADR-003 puts each app in a container and gives the install and the start of an app to glasshouse, not to farglass.
jad makes one container for each repo, for development. An app for a desktop has a different life: a user installs it one time and starts it many times.
Each app must run in its own cgroup, because the cgroup is the subject of each rule (ADR-006).
The user wants recipes: for example, a user starts Firefox from a container.

## Decision
glasshouse has an app service. It is a client of the hub, as jad is.

- A recipe is one text file that describes an app: the base image, the packages, the command, the icon, and what the app needs. The needs are a window, sound, a port for a web page, folders, and egress.
- Install: the app service builds a container image from the recipe with rootless podman and keeps it on the data partition. It writes a desktop entry for the app into the data directory of the user.
- Start: the launcher of farglass shows the entry. The entry calls the app service. The app service starts the container in its own cgroup, in a zone app (ADR-007). The container gets only the sockets and the folders that the recipe names and the hub grants.
- Update: the app service builds each image again on a schedule. Thus an app gets the security updates of its packages without a new system image.
- glasshouse supplies signed recipes. Brave is the first recipe and the web browser of the system, and Firefox is a second example. The image brings the container image of Brave ready, thus its first start needs no build.
- A user can write a recipe. A recipe of a user gets no grant by default.
- System parts, for example a driver or an agent: an operator adds a signed system extension through the admin service (ADR-009).

jad stays the tool for development containers.
The home directories do not permit the start of a program file. A program runs only in a container.
apt on the host is not possible, and the root gets no writable layer.

## Consequences
- The app service is a new component of glasshouse. Its split with jad needs care: the two start rootless podman containers, and only the hub can hold the grants.
- farglass needs no change for the launcher: it reads desktop entries and starts each app in its own scope.
- The first start of an app needs a build, which takes minutes and needs egress to the package source. A machine without that egress needs images that come ready.
- The data of an app is in a subvolume of the user, with a quota (ADR-010). When a user removes an app, the app service can keep that data or remove it also.
- A web app on the origin of the shell can read the session of the user. Thus each web app from a container gets a subdomain of its own, with a wildcard certificate (ADR-013).
- A build on the machine means that two machines can have different package versions of one app. The admin service must show the age of each app image.
- A system extension can break the next image. The admin service must check each extension against a new image before the change of the slot.
