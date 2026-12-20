---
id: I013
title: The place of the web browser: host image or first recipe
status: promoted
tags: [apps, network, browser]
promoted_to: ADR-011
---

## Idea
The user wants a web browser on the machine, and names Brave. The place of the browser has two candidates:

- A package in the host image. The browser starts fast and needs no container. But each browser update is a new system image and a new boot. Brave is not in Debian, thus the image gets a second package source. The toolkit, the fonts, and Mesa come into the root.
- The first recipe (ADR-011). The browser runs in a container and updates apart from the image. The image can bring the container image ready, thus the first start needs no build. The host stays without an app, as ADR-003 says.

The second candidate fits the other decisions. A browser is the program with the most security updates and the largest attack surface.

For a public page, the shell can also open the link in a tab of the client browser. Then no browser on the machine is necessary.

## Why
An administrator opens the web page of a device in a closed network through the machine.
Without an answer, that work needs a second tool, and the egress address for each user (ADR-007) has no use for web traffic.
A browser is also the program with the most security updates, thus it must not be in the system image.
