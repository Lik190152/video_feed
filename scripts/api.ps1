function api {
  param(
    [string]$Path,
    [hashtable]$Body = @{},
    [string]$Token = "",
    [int]$Port = 8081
  )
  $headers = @{}
  if ($Token) { $headers["Authorization"] = "Bearer $Token" }
  $bytes = [Text.Encoding]::UTF8.GetBytes((ConvertTo-Json $Body -Compress))
  try {
    $r = Invoke-WebRequest -UseBasicParsing -Method Post -Uri "http://localhost:$Port$Path" `
         -ContentType "application/json; charset=utf-8" -Headers $headers -Body $bytes
    $global:LAST = $r.Content | ConvertFrom-Json
    "HTTP $($r.StatusCode) $($r.Content)"
  } catch {
    $resp = $_.Exception.Response
    if ($resp) {
      $reader = New-Object IO.StreamReader($resp.GetResponseStream())
      "HTTP $([int]$resp.StatusCode) $($reader.ReadToEnd())"
    } else {
      "ERROR $($_.Exception.Message)"
    }
  }
}