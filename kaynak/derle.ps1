# Kadran.exe ve Kadran-Setup.exe'yi kaynaktan derler. Windows'un içindeki C# derleyicisi yeter.
# Builds both programs from source with the C# compiler that ships with Windows.
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
$csc = Join-Path $env:WINDIR "Microsoft.NET\Framework64\v4.0.30319\csc.exe"
$ortak = "/nologo", "/target:winexe", "/optimize+", "/codepage:65001", "/win32icon:..\uygulama\kadran.ico"
& $csc $ortak /win32manifest:kadran.manifest /out:..\Kadran.exe Basla.cs Kadran.cs Cuda.cs Dil.cs Imza.cs SurumKadran.cs
if ($LASTEXITCODE) { exit 1 }
& $csc $ortak /win32manifest:setup.manifest /out:..\Kadran-Setup.exe /r:System.IO.Compression.dll /r:System.IO.Compression.FileSystem.dll KurAna.cs Kur.cs Dil.cs Imza.cs SurumSetup.cs
