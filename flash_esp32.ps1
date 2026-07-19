Write-Host "Жду COM3..."
while (-not ([System.IO.Ports.SerialPort]::GetPortNames() -contains 'COM3')) {
    Start-Sleep -Milliseconds 200
}
Write-Host "COM3 найден, запускаю прошивку..."
C:\tinygo\bin\tinygo.exe flash -target=esp32-coreboard-v2 -port=COM3 .