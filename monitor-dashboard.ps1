# Holiday Bingo - AI Team Dashboard
# Run this in PowerShell to monitor all AI agents in real-time

param(
    [int]$RefreshSeconds = 10
)

function Get-ModuleStatus {
    $modules = @(
        @{Name="Card Generator"; Path="pkg/cardgen/cardgen.go"; Test="pkg/cardgen/cardgen_test.go"},
        @{Name="Game Engine"; Path="pkg/gameengine/gameengine.go"; Test="pkg/gameengine/gameengine_test.go"},
        @{Name="Unsplash Client"; Path="pkg/unsplash/unsplash.go"; Test="pkg/unsplash/unsplash_test.go"},
        @{Name="Gallery Manager"; Path="pkg/gallery/gallery.go"; Test="pkg/gallery/gallery_test.go"},
        @{Name="PDF Generator"; Path="pkg/pdfgen/pdfgen.go"; Test="pkg/pdfgen/pdfgen_test.go"},
        @{Name="Main App"; Path="cmd/main.go"; Test=""},
        @{Name="Frontend"; Path="frontend/src/App.tsx"; Test=""}
    )
    
    foreach ($module in $modules) {
        $status = "⏳ Pending"
        $testStatus = ""
        
        if (Test-Path $module.Path) {
            $status = "✅ Exists"
            
            if ($module.Test -and (Test-Path $module.Test)) {
                $testStatus = " (✅ Tests)"
            } elseif ($module.Test) {
                $testStatus = " (❌ No tests)"
            }
        }
        
        Write-Host ("{0,-20} {1}{2}" -f $module.Name, $status, $testStatus)
    }
}

function Get-BlockerStatus {
    if (Test-Path "BLOCKERS.md") {
        $blockers = Select-String -Path "BLOCKERS.md" -Pattern "\[BLOCKER\]"
        if ($blockers) {
            Write-Host "`n🚨 ACTIVE BLOCKERS:" -ForegroundColor Red
            $blockers | ForEach-Object { Write-Host "  $_" -ForegroundColor Yellow }
        } else {
            Write-Host "`n🟢 No blockers" -ForegroundColor Green
        }
    }
}

function Get-TestResults {
    Write-Host "`nRunning tests..." -ForegroundColor Cyan
    $testOutput = go test ./pkg/... -cover 2>&1 | Out-String
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ All tests passing" -ForegroundColor Green
        
        # Extract coverage
        $coverage = $testOutput | Select-String -Pattern "coverage: (\d+\.\d+)%"
        if ($coverage) {
            Write-Host "📊 Coverage: $($coverage.Matches.Groups[1].Value)%" -ForegroundColor Cyan
        }
    } else {
        Write-Host "❌ Test failures detected" -ForegroundColor Red
        Write-Host $testOutput
    }
}

function Get-GitStatus {
    Write-Host "`nGit Status:" -ForegroundColor Cyan
    $status = git status --short
    if ($status) {
        Write-Host $status
    } else {
        Write-Host "  Clean working directory" -ForegroundColor Green
    }
}

function Get-TimeElapsed {
    param([datetime]$StartTime)
    
    $elapsed = (Get-Date) - $StartTime
    $remaining = [TimeSpan]::FromMinutes(90) - $elapsed
    
    Write-Host ("`nTime Elapsed: {0:mm}:{0:ss}" -f $elapsed) -ForegroundColor Yellow
    Write-Host ("Time Remaining: {0:mm}:{0:ss}" -f $remaining) -ForegroundColor $(if ($remaining.TotalMinutes -lt 15) { "Red" } else { "Green" })
}

# Main loop
$startTime = Get-Date
Write-Host "🚀 Holiday Bingo AI Team Dashboard" -ForegroundColor Cyan
Write-Host "Started at: $($startTime.ToString('HH:mm:ss'))" -ForegroundColor Cyan
Write-Host "Refresh interval: $RefreshSeconds seconds" -ForegroundColor Cyan
Write-Host ("="*60)

while ($true) {
    Clear-Host
    
    Write-Host "🚀 Holiday Bingo AI Team Dashboard" -ForegroundColor Cyan
    Write-Host ("="*60)
    
    Get-TimeElapsed -StartTime $startTime
    
    Write-Host "`n📦 Module Status:" -ForegroundColor Cyan
    Get-ModuleStatus
    
    Get-BlockerStatus
    
    Get-TestResults
    
    Get-GitStatus
    
    Write-Host "`n" ("="*60)
    Write-Host "Press Ctrl+C to exit | Next refresh in $RefreshSeconds seconds..."
    
    Start-Sleep -Seconds $RefreshSeconds
}
