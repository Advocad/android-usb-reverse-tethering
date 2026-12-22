function Test-WindowsPayloadPath {
 param([string]$Path)
 foreach($part in $Path.Split('/')) {
  if (-not $part -or $part -match '[\\:*?"<>|\p{Cc}]|[. ]\z' -or
      $part -match '\A(?:CON|PRN|AUX|NUL|COM[1-9\u00B9\u00B2\u00B3]|LPT[1-9\u00B9\u00B2\u00B3]) *(?:\.|\z)') {
   return $false
  }
 }
 return $true
}

function Get-WindowsPayloadInventory {
 param([string]$Directory,[string]$Prefix='',[switch]$Installed)
 $folder=Get-Item -LiteralPath $Directory -Force
 if (-not $folder.PSIsContainer -or ($folder.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
  throw "Invalid Windows payload directory: $Directory"
 }
 foreach($item in Get-ChildItem -LiteralPath $Directory -Force) {
  $name=$Prefix+$item.Name
  if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) {throw "Windows payload contains a link: $name"}
  if ($item.PSIsContainer) {
   Get-WindowsPayloadInventory $item.FullName ($name+'/') -Installed:$Installed
  } elseif (-not $Installed -or $name -cnotin @('unins000.exe','unins000.dat')) {
   (Get-FileHash -LiteralPath $item.FullName -Algorithm SHA256).Hash.ToLowerInvariant()+'  '+$name
  }
 }
}

function Read-WindowsPayloadInventory {
 param([string]$Path)
 $file=Get-Item -LiteralPath $Path -Force
 if ($file.PSIsContainer -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
  throw "Invalid staged Windows payload inventory: $Path"
 }
 Get-Content -LiteralPath $Path -Encoding UTF8
}

function Get-PortablePayloadInventory {
 param([string]$ArchivePath)
 Add-Type -AssemblyName System.IO.Compression.FileSystem
 $archive=[IO.Compression.ZipFile]::OpenRead($ArchivePath)
 try {
  foreach($entry in $archive.Entries) {
   $name=$entry.FullName.Replace('\','/')
   # Compress-Archive in Windows PowerShell adds records for folders that hold only folders.
   if ($name.EndsWith('/') -and $entry.Length -eq 0 -and -not ($entry.ExternalAttributes -band 0x400) -and
       (Test-WindowsPayloadPath $name.TrimEnd('/'))) {continue}
   $unixType=($entry.ExternalAttributes -shr 16) -band 0xf000
   if ($name.EndsWith('/') -or ($entry.ExternalAttributes -band 0x410) -or ($unixType -notin @(0,0x8000))) {
    throw "Portable ZIP entry is not a regular file: $name"
   }
   $stream=$entry.Open()
   try {
    (Get-FileHash -InputStream $stream -Algorithm SHA256).Hash.ToLowerInvariant()+'  '+$name
   } finally {$stream.Dispose()}
  }
 } finally {$archive.Dispose()}
}

function Assert-WindowsPayloadInventory {
 param([string[]]$Expected,[string[]]$Actual,[string]$Description)
 if (-not $Expected) {throw 'Staged Windows payload inventory is empty'}
 $pending=[Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
 $names=[Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
 foreach($line in $Expected) {
  if ($line -cnotmatch '\A[a-f0-9]{64}  (.+)\z' -or
      -not (Test-WindowsPayloadPath $Matches[1]) -or -not $names.Add($Matches[1])) {
   throw 'Staged Windows payload inventory has an invalid or duplicate path'
  }
  [void]$pending.Add($line)
 }
 foreach($line in $Actual) {
  if (-not $pending.Remove($line)) {throw "Unexpected, duplicate, or changed file in ${Description}: $($line.Substring(66))"}
 }
 if ($pending.Count) {
  throw "Missing files in ${Description}: $(($pending | ForEach-Object {$_.Substring(66)}) -join ', ')"
 }
}
