# verify_e2e.ps1
Write-Host "Starting E2E Verification..." -ForegroundColor Green

# 1. Build Binaries
Write-Host "Building binaries..."
go build -o bin/control-plane.exe ./cmd/control-plane
go build -o bin/dataplane.exe ./cmd/dataplane
go build -o bin/loadgen.exe ./cmd/loadgen

# 2. Start Control Plane
Write-Host "Starting Control Plane..."
$cp = Start-Process -FilePath "./bin/control-plane.exe" -PassThru
Start-Sleep -Seconds 2

# 3. Start Data Plane
Write-Host "Starting Data Plane..."
$dp = Start-Process -FilePath "./bin/dataplane.exe" -PassThru
Start-Sleep -Seconds 2

# 4. Run Load Generator
Write-Host "Running Load Generator..."
./bin/loadgen.exe

# 5. Check Metrics
Write-Host "Checking Metrics..."
Write-Host "Control Plane Metrics (Global Limit):"
Invoke-RestMethod -Uri "http://localhost:9090/metrics" | Select-String "adrlg_global_limit"
Write-Host "Data Plane Metrics (Request Count):"
Invoke-RestMethod -Uri "http://localhost:9091/metrics" | Select-String "adrlg_requests_total"

# 6. Cleanup
Write-Host "Stopping processes..."
Stop-Process -Id $cp.Id -Force
Stop-Process -Id $dp.Id -Force

Write-Host "Verification Complete!" -ForegroundColor Green
