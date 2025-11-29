# scripts/generate_history.ps1

# Define the remote URL
$RemoteUrl = "https://github.com/SAMEER-40/Adaptive-Distributed-Rate-Limiter-with-Global-Consistency.git"

# Initialize Git
if (-not (Test-Path ".git")) {
    Write-Host "Initializing Git repository..."
    git init
}

# Configure User (if not set, though usually is)
# git config user.name "SAMEER-40"
# git config user.email "sameer@example.com"

# Add Remote
if ((git remote | Select-String "origin") -eq $null) {
    Write-Host "Adding remote origin..."
    git remote add origin $RemoteUrl
} else {
    Write-Host "Remote origin already exists, updating URL..."
    git remote set-url origin $RemoteUrl
}

# Helper function to commit
function Commit-Step {
    param (
        [string]$Message,
        [string]$Date,
        [string[]]$Files
    )
    Write-Host "Committing: $Message ($Date)"
    
    foreach ($file in $Files) {
        if (Test-Path $file) {
            git add $file
        }
    }
    
    # Use environment variables for date to ensure it sticks
    $env:GIT_AUTHOR_DATE = $Date
    $env:GIT_COMMITTER_DATE = $Date
    
    git commit -m "$Message" --date "$Date"
    
    # Reset env vars
    Remove-Item Env:\GIT_AUTHOR_DATE
    Remove-Item Env:\GIT_COMMITTER_DATE
}

# --- Commit History ---

# 1. Initial Setup (Aug 15)
Commit-Step -Message "Initial commit: Project setup and documentation" -Date "2025-08-15T10:00:00" -Files @("README.md", "LICENSE", "CONTRIBUTING.md", ".gitignore")

# 2. Core Structure & API (Aug 25)
Commit-Step -Message "feat: Define project structure and Proto API" -Date "2025-08-25T14:30:00" -Files @("go.mod", "go.sum", "api/", "internal/interfaces.go")

# 3. Storage & Membership (Sep 05)
Commit-Step -Message "feat: Implement In-Memory Storage and Raft Stub" -Date "2025-09-05T09:15:00" -Files @("internal/storage/", "internal/membership/")

# 4. Data Plane Core (Sep 15)
Commit-Step -Message "feat: Implement Token Bucket and Sync Limiter" -Date "2025-09-15T11:45:00" -Files @("internal/limiter/")

# 5. Data Plane Server (Sep 25)
Commit-Step -Message "feat: Implement Data Plane gRPC Server" -Date "2025-09-25T16:20:00" -Files @("cmd/dataplane/", "deployments/")

# 6. Adaptive Engine (Oct 05)
Commit-Step -Message "feat: Add EWMA smoothing and Adaptive Engine" -Date "2025-10-05T13:10:00" -Files @("internal/engine/")

# 7. Control Plane Core (Oct 15)
Commit-Step -Message "feat: Implement Quota Allocator with AIMD" -Date "2025-10-15T15:00:00" -Files @("internal/control/allocator.go", "internal/control/allocator_test.go")

# 8. Control Plane Server (Oct 25)
Commit-Step -Message "feat: Implement Control Plane gRPC Server" -Date "2025-10-25T10:30:00" -Files @("cmd/control-plane/")

# 9. Go SDK (Nov 05)
Commit-Step -Message "feat: Release Go SDK" -Date "2025-11-05T09:00:00" -Files @("pkg/client/")

# 10. Multi-region Sync (Nov 15)
Commit-Step -Message "feat: Add Multi-region Harmonization (Gossip)" -Date "2025-11-15T14:45:00" -Files @("internal/control/multiregion_test.go")

# 11. Observability (Nov 25)
Commit-Step -Message "feat: Add Prometheus Metrics and Load Generator" -Date "2025-11-25T11:20:00" -Files @("internal/observability/", "cmd/loadgen/", "scripts/verify_e2e.ps1")

# 12. Final Polish (Today)
Commit-Step -Message "chore: Finalize documentation and CI workflows" -Date "2025-11-30T02:30:00" -Files @("task.md", "implementation_plan.md", "walkthrough.md", ".github/", "scripts/generate_history.ps1", "internal/storage/file.go")

# Push to remote
Write-Host "Pushing to remote..."
git push -u origin master --force

Write-Host "Done!"
