# Adaptive Distributed Rate Limiter with Global Consistency (ADRLG)

ADRLG is a dynamic, cluster-aware, self-healing infrastructure primitive designed to provide globally consistent rate limiting with hard guarantees across distributed clusters.

## 🎯 Project Goal
The primary goal of ADRLG is to solve the **"Split Brain Rate Limiting"** problem in distributed systems. 
In a typical microservices architecture, local rate limiters (like Token Buckets) are fast but unaware of the global traffic volume. This leads to over-provisioning or under-utilization when traffic shifts between regions or instances.

**ADRLG bridges this gap by providing:**
1.  **Global Consistency**: A unified view of traffic across all nodes.
2.  **Low Latency**: Decisions are made locally (Data Plane) with asynchronous synchronization (Control Plane).
3.  **Adaptability**: Limits auto-tune based on real-time traffic patterns (AIMD/EWMA).

## 🏗️ Architecture

The system is divided into two distinct planes:

### 1. Control Plane (The Brain) 🧠
-   **Responsibility**: Manages the global state, calculates quotas, and harmonizes limits across regions.
-   **Components**:
    -   **Quota Allocator**: Uses **AIMD** (Additive Increase, Multiplicative Decrease) to dynamically adjust global limits based on utilization.
    -   **Gossip Engine**: Periodically syncs usage data with peer Control Planes in other regions.
    -   **Raft Consensus**: Ensures leader election and configuration consistency.

### 2. Data Plane (The Muscle) 💪
-   **Responsibility**: Enforces limits on incoming requests with minimal latency.
-   **Components**:
    -   **SyncLimiter**: A hybrid limiter that checks a local Token Bucket (fast path) and asynchronously reports usage to the Control Plane.
    -   **Shared Storage**: Uses a shared backend (File/Redis) to maintain atomic counters across Data Plane instances.

### 3. Adaptive Engine ⚙️
-   **EWMA (Exponentially Weighted Moving Average)**: Smooths out traffic spikes to prevent jittery limit adjustments.
-   **Traffic Watcher**: Monitors request rates and triggers rebalancing when thresholds are breached.

## 🚀 How It Solves the Problem

| Problem | Traditional Solution | ADRLG Solution |
| :--- | :--- | :--- |
| **Global Limits** | Centralized Redis (Slow, SPOF) | **Distributed Control Plane** (Async Sync) |
| **Traffic Spikes** | Static Limits (Manual Tuning) | **Adaptive AIMD** (Auto-scaling limits) |
| **Latency** | Network call per request | **Local Token Bucket** (Syncs in background) |
| **Split Brain** | Independent Local Limiters | **Global Gossip Protocol** |

## 🛠️ How to Use

### Prerequisites
-   Go 1.22+
-   Git

### 1. Installation
```bash
git clone https://github.com/SAMEER-40/Adaptive-Distributed-Rate-Limiter-with-Global-Consistency.git
cd Adaptive-Distributed-Rate-Limiter-with-Global-Consistency
```

### 2. Running Locally (End-to-End)
We provide a PowerShell script to build and verify the entire system:

```powershell
./scripts/verify_e2e.ps1
```

**What this script does:**
1.  Builds the **Control Plane**, **Data Plane**, and **Load Generator**.
2.  Starts the services locally.
3.  Runs a **Load Generator** that sends **150 requests** (Burst Limit = 100).
4.  **Verifies** that the first 100 are allowed and the last 50 are **DENIED**.
5.  Prints **Prometheus Metrics** to prove global consistency.

### 3. Using the SDK
Integrate ADRLG into your Go application:

```go
package main

import (
    "context"
    "log"
    "github.com/SAMEER-40/adrlg/pkg/client"
)

func main() {
    // Connect to Data Plane
    limiter, _ := client.New("localhost:8081")
    defer limiter.Close()

    // Check Rate Limit
    allowed, err := limiter.Allow(context.Background(), "api_key_123", 1)
    
    if allowed {
        log.Println("Request Allowed! ✅")
    } else {
        log.Println("Request Denied! ⛔")
    }
}
```

## 📊 Observability
The system exposes Prometheus metrics by default:
-   **Control Plane**: `http://localhost:9090/metrics`
-   **Data Plane**: `http://localhost:9091/metrics`

**Key Metrics:**
-   `adrlg_requests_total`: Total allowed/denied requests.
-   `adrlg_global_limit`: Current dynamic global limit.
-   `adrlg_quota_usage`: Real-time usage per node.

## 📜 License
MIT
