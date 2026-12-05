# Clusters

Flux entrypoint for the `home` cluster. Units and their dependencies: [architecture](../docs/architecture.md#flux-units).

- `home/flux-system/`: root units and sources, applied by `make flux-bootstrap` (not reconciled by Flux itself)
- `home/flux-system/sources/`: `GitRepository`, `HelmRepository` objects and `platform-settings`
- `home/infra.yaml`, `home/platform.yaml`, `home/platform-notify.yaml`: one Flux unit per shared capability
- `home/app-<app>-<env>.json`: one Flux unit per app instance, rendered from v2 records by `make v2-render` ([start a new app](../docs/apps.md#start-a-new-app))
- `home/kustomization.yaml`: the list of active units
