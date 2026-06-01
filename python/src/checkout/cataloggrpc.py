from __future__ import annotations


class Client:
    """Koan 3 target: implement checkout.PriceLookup with a gRPC catalog client."""

    def __init__(self, address: str) -> None:
        raise NotImplementedError(
            "Implement the Python gRPC client in Koan 3. "
            f"It should connect to the catalog server at {address}."
        )
