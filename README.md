# Adaptive Distributed Rate Limiter with Global Consistency (ADRLG)

ADRLG is a dynamic, cluster-aware, self-healing infrastructure primitive designed to provide globally consistent rate limiting with hard guarantees across distributed clusters.

## Features

- **Global Consistency**: Ensures limits like "100 req/sec across 8 servers" are respected.
- **Adaptive Engine**: Auto-tunes limits based on traffic patterns using EWMA and congestion control algorithms.
- **High Performance**: Non-blocking fast path for data-plane rate limiting.
- **Pluggable Storage**: Supports In-Memory, Redis, and Etcd backends.
- **Multi-Protocol**: gRPC-based API with SDKs for Go, Python, and Node.js.

## Architecture

### Control Plane (The Brain)
- Manages membership, quota assignment, and multi-region harmonization.
- Uses Raft/SWIM for consensus and failure detection.

### Data Plane (The Fast Path)
- Local limiter running on each node.
- Uses Token Bucket + GCRA + Concurrency Limiter hybrid.
- Syncs shared counters via CRDTs or delta state.

## Getting Started

### Prerequisites
- Go 1.21+
- Docker & Docker Compose

### Running Locally
```bash
docker-compose up --build
```

## Contributing
See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License
MIT
