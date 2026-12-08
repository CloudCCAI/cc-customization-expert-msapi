# CloudCC Frontend Assets

This directory is managed by the Go skill template without creating an external frontend build project.

- Put client scripts and their resource configs under `frontend/scripts/<objectApi>/<name>/`.
- Put pagecomponent source files under `frontend/pagecomponents/<name>/`.
- Put prebuilt UMD bundles under `frontend/build/`, or initialize the optional locked Vue 2 workspace with `cloudcc init pagecomponent-build . --install`.
- `cloudcc build pagecomponent <name>` builds locally; `cloudcc publish pagecomponent <name> --build` builds then publishes, while direct prebuilt-bundle upload remains supported.
