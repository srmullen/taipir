# CORS stays wildcard-open even once the UI is served same-origin

`Access-Control-Allow-Origin: *` was added for the Vite dev server's cross-origin proxy and no longer strictly needs to be wildcard now that the embedded UI is served same-origin from `taipir server` (docs/adr/0009-web-ui-embedded-in-binary.md). We deliberately left it wildcard rather than restricting it in a "production" mode: the API has no authentication anywhere yet, so anyone with network access to the port already has full access via `curl` — a same-origin CORS restriction would block browser-based tools without stopping anything a script can already do. Restricting it would be closing a door that isn't locked anywhere else, while adding a dev/prod mode flag to maintain. Revisit this if/when the API grows authentication.

## Status

accepted
