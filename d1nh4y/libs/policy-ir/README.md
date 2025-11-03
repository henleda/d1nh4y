# Policy Intermediate Representation (IR)

This module will host the shared schema used across the backend, simulator, and UI to describe policies in a vendor-neutral format.

## Draft Structure

```yaml
version: 0.1.0
metadata:
  name: restrict-sensitive-syscalls
  description: Block privileged workloads from invoking sensitive syscalls
selectors:
  - labels: ["pci"]
    syscall: open
actions:
  - type: block
outputs:
  - type: tetragon
    mode: dry-run
```

The schema should stay lean during the MVP while allowing forward compatibility with enforcement backends such as Cilium, Tetragon, Falco, and Pixie enrichments.

