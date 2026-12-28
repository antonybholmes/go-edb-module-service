# go-edb-module-service

API server

## Build Tips

1. Install `go install golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest` to optimize field order.
2. Run `~/go/bin/fieldalignment -fix .`

## mysql

1. Seems to prefer passwords without special characters.

## Clean

https://nicolaiarocci.com/how-to-remove-a-file-from-git-history/

# go-edb-server

# Api gateway

Use create_api_gateway_key.sh to generate a key and use api gateway integrations to Overwrite the header X-Origin-Verify with this key so we can auth
from this url
