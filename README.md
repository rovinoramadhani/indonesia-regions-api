# indonesia-regions-grpc

Lightweight gRPC lookup service for Indonesian provinces, regencies/cities,
districts, and postal codes. The service reads local JSON snapshots at startup;
it does not require PostgreSQL or a network connection to load its data.

## Run

```bash
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
python -m regions_grpc.server
```

By default the server listens on `0.0.0.0:50051`. Set `--host` and `--port` to
change the address:

```bash
python -m regions_grpc.server --host 127.0.0.1 --port 50052
```

The server uses plaintext gRPC. Put it behind an appropriately secured
connection or configure transport security before exposing it to untrusted
networks.

## API

The protobuf definition is in [`regions_grpc/regions.proto`](regions_grpc/regions.proto).
`RegionsService` exposes:

| RPC | Behavior |
|---|---|
| `Get` | Finds a region by level and code. Postal-code lookups return every matching district because one postal code can cover multiple districts. |
| `List` | Lists all records at a level; `parent_code` filters regencies by province and districts by regency. For postal codes, it matches a province, regency, or district code. `postal_code` is an additional postal-code filter. |
| `Validate` | Returns `valid` for a code and, optionally, its parent. Postal-code parent checks accept a province, regency, or district code. |

Levels are `PROVINCE`, `REGENCY`, `DISTRICT`, and `POSTAL_CODE`. Region codes
and postal codes are strings. An empty required code or an unsupported filter
returns `INVALID_ARGUMENT`; `Get` returns `NOT_FOUND` when there is no match,
while `Validate` returns `valid: false`.

Python clients can use the generated stubs:

```python
import grpc

from regions_grpc import regions_pb2, regions_pb2_grpc

with grpc.insecure_channel("localhost:50051") as channel:
    client = regions_pb2_grpc.RegionsServiceStub(channel)
    result = client.Get(
        regions_pb2.GetRequest(level=regions_pb2.PROVINCE, code="11")
    )
    print(result.items[0].name)  # Aceh
```

Regenerate the Python bindings after editing the proto file with:

```bash
python -m pip install grpcio-tools==1.86.1
python -m grpc_tools.protoc -I. --python_out=. --grpc_python_out=. regions_grpc/regions.proto
```

Run the tests with `python -m unittest discover -s tests`.

## Data and attribution

The bundled `regions_grpc/data/*.json` files are from
[rovinoramadhani/indonesia-regions-postal-code](https://github.com/rovinoramadhani/indonesia-regions-postal-code),
pinned to commit `39953468c36a0d3060160f6483aa54670c9390ba`. They contain
38 provinces, 514 regencies/cities, 7,285 districts, and 11,580 postal-code
to district mappings. A postal code can map to multiple districts. The data
originates from cahya dsn; see the upstream repository's LICENSE for the
MIT license and source-data attribution.
