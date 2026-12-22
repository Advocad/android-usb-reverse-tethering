param(
 [Parameter(Mandatory)][string]$Tag,
 [string]$BuildInfoPath
)
$ErrorActionPreference='Stop'
$ref="refs/tags/$Tag"
$commit=$env:GITHUB_SHA
if ($env:GITHUB_REF -cne $ref -or $commit -cnotmatch '\A[0-9a-f]{40}\z' -or
    $env:GITHUB_WORKFLOW_SHA -cne $commit -or
    $env:GITHUB_WORKFLOW_REF -cne "$env:GITHUB_REPOSITORY/.github/workflows/release.yml@$ref") {
 throw 'GitHub run and workflow must originate from the release tag and commit'
}
$head=git rev-parse --verify HEAD
if ($LASTEXITCODE -ne 0 -or $head -cne $commit) {throw 'Checked-out HEAD does not match the GitHub run commit'}
$version=Get-Content -Raw -LiteralPath version.json | ConvertFrom-Json
if ($Tag -cne ('v'+$version.version)) {throw 'Tag does not match version.json'}
if ($BuildInfoPath) {
 $buildInfo=Get-Content -Raw -LiteralPath $BuildInfoPath | ConvertFrom-Json -AsHashtable -NoEnumerate
 if ($buildInfo -isnot [System.Collections.IDictionary] -or $buildInfo['commit'] -isnot [string] -or
     $buildInfo['commit'] -cne $commit) {throw 'BUILD-INFO.json does not identify the GitHub run commit'}
}

# Fetch the exact remote ref again so a stale local tag cannot pass this check.
git fetch --no-tags origin $ref
if ($LASTEXITCODE -ne 0) {throw 'Could not fetch the release tag from origin'}
$tagCommit=git rev-parse --verify 'FETCH_HEAD^{commit}'
if ($LASTEXITCODE -ne 0 -or $tagCommit -cne $commit) {throw 'Remote release tag does not resolve to the GitHub run commit'}
