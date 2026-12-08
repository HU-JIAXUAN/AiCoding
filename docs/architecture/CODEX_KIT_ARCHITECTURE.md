# Codex Kit Architecture

Status: Accepted and Frozen

AiCoding 是 Codex kit 的平台集成仓库。当前 main 的可观测标准是 Go-first 控制面、Taskfile 短路由、PowerShell 专项保留。

## Ownership

AiCoding owns:

- `config/kit-registry.json` and `config/kits/*.json`;
- Go CLI under `cmd/aicoding` and `internal/*`;
- Taskfile routing;
- `.github/workflows/aicoding-ci.yml`;
- repository hooks and governance docs;
- CodingKit external assets under `CodingKit/examples`, `CodingKit/modules`, `CodingKit/platforms`, `CodingKit/tests`, and `CodingKit/tools`.

AiCoding does not own canonical skill source. `CodingKit/agents/skills` is a read-only submodule dependency.

## Runtime Boundary

Plugin runtime state is managed through supported install/update/verify flows. Install and update compare the released source package `BUILDINFO.json` with the installed cache, refresh drift through the Codex plugin CLI, and write AiCoding install state only after the cache matches. A disabled plugin is never silently re-enabled. Do not edit Codex plugin cache directly and do not copy CodingKit asset directories into plugin packages.

The embedded architecture package exposes one runtime entry, `aicoding-architecture`, routing internal `GUIDE.md` files for layering, objects, data, management, lifecycle, dependencies, configuration and extension. Each topic owns its definitions; shared references provide indices and common checks. New-module work starts with manuals, schematics, a functional block diagram and explicit MCU resource/function/ISR answers, then follows concrete design and integration steps. Embedded modularization, platform adaptation and decoupling load this entry and select only the affected guides. Boundary migrations must verify operation ownership, missing provider APIs, the affected call chain, test substitutes and failure contracts; file moves and compilation alone do not prove layering. The released package is built and validated in Codex-Skills before this repository advances its gitlink; installation refresh remains a separate Marketplace operation.

The C coding runtime entry is `C语言编程规范`, provided by the released Codex-Skills dependency. Its main Skill and `rules.md` route sixteen internal guides. The 67 retained mandatory rules keep their original numbers, titles, explanations and exceptions in their owning topic rule files. The 138 indexed principles, rules and recommendations keep their original identities. Global objects may omit `g_`. Projects that use it reserve it for externally linked non-static global objects. Static objects use `s_`, block indentation uses four spaces, and declaration comments align separately. Header and declaration templates are local assets, and comment alignment defaults to four-column Tab stops. `config/dependency-governance.json` declares this exact runtime name through `skills.pluginAllowedNames`; all other plugin directories still require the configured `aicoding-` prefix. The standalone namespace policy is unchanged.

The C kit uses canonical ASCII source ID `c-language-standard` and internal capability IDs `aicoding-c-language-*`; cross-Skill instructions and platform commands use runtime name `C语言编程规范`. C99 remains the language baseline and the existing project checker policy contract.

The plugin also provides `aicoding-cs-file-header` for projects that adopt the C# source-header convention. The skill ships the file and EditorConfig templates and the Python CLI for generating and checking the public member index. Its initializer can also add or update a managed C# rules block in the project’s `AGENTS.md`. AiCoding installs and refreshes it through the same Marketplace package.

For WPF interface design, the Marketplace plugin exposes `aicoding-wpf-html-prototype`. Its single-file HTML template lets reviewers try window sizes and application states offline. Once the user approves the prototype, the workflow maps it to a XAML view with design-time data before connecting the real ViewModel.

Standalone runtime exposure uses `%USERPROFILE%\.agents\skills` as the canonical root. `%USERPROFILE%\.codex\skills` is a compatibility root that must not retain a second registered copy after profile convergence. Profile migration may back up an unmanaged registered path only when explicitly requested, and records a rollback manifest under the user Codex backup area.

The `full` profile exposes the DFE requirements discovery skill as `$dfe` through a junction to `standalone/dfe` in Codex-Skills.

The released C kit bundles the read-only identifier checker and pinned parser requirements for rules 3.3 and 3.5. Project policies may use `{python}` to select the Hook interpreter; native and namespace-qualified tool events share the same bounded checker. Package contents, installed-cache synchronization, Hook trust and checks of current project files are separate evidence. Missing checkers or dependencies remain unverified.

MathWorks standalone registration uses the canonical user root and migrates verified legacy registrations with non-recursive junction removal and rollback records. The registration utility preserves edited copies and links owned by another source; its regression covers idempotence, safe detachment and content preservation.

## Dependency Direction Boundary

AiCoding is the composition root. It may register and operate lower-level Kits, Skills and MCP components; those capabilities must not depend on or observe AiCoding.

```text
platform -> integration -> capability -> runtime
```

Product namespaces are reserved for the upper layers. A generic capability keeps domain names, receives runtime configuration through its manifest, and exposes no platform workflow prompt. Stable asset identities do not include versions; versions remain in metadata, documentation, changelog and release authority surfaces.

The executable contract is `config/dependency-governance.json`; `bin/aicoding.exe governance dependencies --json` validates registry coverage, dependency edges, namespace leakage, Skill/MCP responsibility, version opacity and README badge authority.

## External Standalone Skill Chain

GitHub-sourced standalone Skills use nested Git submodules rather than copied source:

```text
AiCoding
-> CodingKit/agents/skills (Codex-Skills submodule)
-> external/<repository> (upstream repository submodule)
-> sourcePaths mapping to the directory containing SKILL.md
-> selected user-level junction
```

Codex-Skills owns the upstream URL, stable-tag policy, pinned gitlink, and external binding manifest. AiCoding owns the runtime name-to-source-path mapping in `config/codex-kit.json`. `standaloneSkillRegistry.skills` records the complete available source catalog; a profile's `standaloneSkills` is an explicit runtime selection and profile convergence removes registered names excluded from that selection. The `full` profile includes all 25 published Matt Pocock engineering/productivity Skills registered from the pinned stable release; upstream `misc` and `in-progress` Skills remain outside the runtime selection. Locally maintained general-purpose Skills map to `standalone/<skill-name>/`, while external Skills map to their exact nested submodule directories. Clone/update verification must initialize submodules recursively, and the runtime audit must continue rejecting duplicate active Skill names.
Codex-Skills resolves updates from the highest non-prerelease semantic-version tag and pins that release commit. Switching to the runtime profile removes only registered junctions with exact target matches. Removing an external Skill from the kit must delete both the AiCoding runtime mapping and the Codex-Skills URL binding/gitlink in the coordinated cross-repository change.

## Default Gates

```powershell
bin\aicoding.exe doctor --all --json
bin\aicoding.exe verify --profile Smoke --json
bin\aicoding.exe lifecycle plan --action install --scope kit --all --json
bin\aicoding.exe test --profile Smoke --json
```

Smoke and Full are independent development profiles. Publication runs
`bin/aicoding.exe test --profile Release --json`. Each run verifies pinned sources and
release notes, writes the ZIP, manifest and SHA-256, and records the tree for the push hook.
Full covers installation behavior. Weekly or manual CI audits cover race, vet and reachable vulnerabilities.

DocSync is enforced by `bin/aicoding.exe docsync`, `.githooks/pre-commit`, and `.github/workflows/aicoding-ci.yml`.

## PowerShell Boundary

PowerShell remains for specialty tooling only: tag planning / overlay compatibility, PowerShell quality, safety, Plan Mode, external skill workflows, and hardware/toolchain diagnostics.
