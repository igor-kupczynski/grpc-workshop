from __future__ import annotations


def serve(address: str = "127.0.0.1:50051") -> None:
    """Koan 2 target: expose catalog.store through CatalogService."""
    raise NotImplementedError(
        "Implement the Python gRPC server in Koan 2. "
        f"It should listen on {address} by default."
    )


def main() -> int:
    serve()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
