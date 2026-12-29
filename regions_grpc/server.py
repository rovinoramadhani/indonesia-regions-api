import argparse
from concurrent import futures

import grpc

from . import regions_pb2_grpc
from .service import RegionsService


def serve(host="0.0.0.0", port=50051):
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    regions_pb2_grpc.add_RegionsServiceServicer_to_server(
        RegionsService(), server
    )
    server.add_insecure_port(f"{host}:{port}")
    server.start()
    server.wait_for_termination()


def main():
    parser = argparse.ArgumentParser(description="Indonesian regions gRPC server")
    parser.add_argument("--host", default="0.0.0.0")
    parser.add_argument("--port", type=int, default=50051)
    args = parser.parse_args()
    serve(args.host, args.port)


if __name__ == "__main__":
    main()
