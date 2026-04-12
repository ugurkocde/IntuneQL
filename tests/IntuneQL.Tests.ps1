BeforeAll {
    Import-Module (Join-Path $PSScriptRoot '..' 'module' 'IntuneQL.psd1') -Force
}

Describe 'IntuneQL Module' {
    Context 'Module loads' {
        It 'Imports without error' {
            { Import-Module (Join-Path $PSScriptRoot '..' 'module' 'IntuneQL.psd1') -Force } |
                Should -Not -Throw
        }
        It 'Exports Start-IntuneQL' {
            Get-Command 'Start-IntuneQL' -Module 'IntuneQL' | Should -Not -BeNullOrEmpty
        }
        It 'Exports IntuneQL alias' {
            Get-Alias 'IntuneQL' | Should -Not -BeNullOrEmpty
        }
        It 'Alias points to Start-IntuneQL' {
            (Get-Alias 'IntuneQL').Definition | Should -Be 'Start-IntuneQL'
        }
    }
    Context 'Function shape' {
        It 'Has CmdletBinding' {
            (Get-Command 'Start-IntuneQL').CmdletBinding | Should -Be $true
        }
        It 'Has -Library switch' {
            (Get-Command 'Start-IntuneQL').Parameters.ContainsKey('Library') | Should -Be $true
        }
        It 'Has -Diff switch' {
            (Get-Command 'Start-IntuneQL').Parameters.ContainsKey('Diff') | Should -Be $true
        }
    }
    Context 'Manifest' {
        It 'Passes Test-ModuleManifest' {
            { Test-ModuleManifest (Join-Path $PSScriptRoot '..' 'module' 'IntuneQL.psd1') } |
                Should -Not -Throw
        }
        It 'Has IntuneQL in AliasesToExport' {
            $m = Test-ModuleManifest (Join-Path $PSScriptRoot '..' 'module' 'IntuneQL.psd1')
            $m.ExportedAliases.Keys | Should -Contain 'IntuneQL'
        }
    }
    Context 'Binary' {
        It 'Windows binary exists' {
            Join-Path $PSScriptRoot '..' 'module' 'bin' 'intuneql-windows-amd64.exe' | Should -Exist
        }
    }
}

AfterAll {
    Remove-Module IntuneQL -Force -ErrorAction SilentlyContinue
}
