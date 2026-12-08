# Global tableau

**How does the whole project stand?** tablo · ref `main` · window 1 · level glance

Legend: `tabloio gates`.

| Id | Task | ❔…📏 ×0 | 🔗 | 🌍 | 🚀 |
|---|---|:-:|:-:|:-:|:-:|
| [`b2c1`](.tableaux/tasks/b2c1.yaml) | **tablo** |  | 🟢 | 🤖👀 | 🧑 |
| [`0d83`](.tableaux/tasks/0d83.yaml) | &nbsp;&nbsp;Bootstrap |  |  |  | ✅ |
| [`4f60`](.tableaux/tasks/4f60.yaml) | &nbsp;&nbsp;Loader |  |  | 🟢 | 🧑 |
| [`8118`](.tableaux/tasks/8118.yaml) | &nbsp;&nbsp;Validator |  |  | 🟢 | 🧑 |
| [`27a3`](.tableaux/tasks/27a3.yaml) | &nbsp;&nbsp;Derivation |  |  | 🟢 | 🧑 |
| [`dada`](.tableaux/tasks/dada.yaml) | &nbsp;&nbsp;Audit |  |  | 🟢 | 🧑 |
| [`4091`](.tableaux/tasks/4091.yaml) | &nbsp;&nbsp;**Views** (3) |  |  | 🟢 | 🧑 |
| [`4ed9`](.tableaux/tasks/4ed9.yaml) | &nbsp;&nbsp;Plumbing command |  |  | 🟢 | 🧑 |
| [`4b4f`](.tableaux/tasks/4b4f.yaml) | &nbsp;&nbsp;Conformance |  |  | 🟢 | 🧑 |
| [`cdb0`](.tableaux/tasks/cdb0.yaml) | &nbsp;&nbsp;Language 0.4 |  |  | 🟢 | 🧑 |
| [`3d4f`](.tableaux/tasks/3d4f.yaml) | &nbsp;&nbsp;Language 0.5 |  | 🟢 | 🤖👀 | 🧑 |

❔ undefined · 📏 unit · 🔗 integrate · 🌍 validate · 🚀 release · 🟢 nominal · ✅ complete · 🧑 a person contributes · 🤖 an agent contributes · 👀 a reviewer accepts.

## Notes

| Rows | Date | Note | From |
|---|---|---|---|
| `b2c1` | 2026-10-26 | Each front end builds and passes on tablo at 0.5.0 by its main (tabloio 77d3972, tablotui 853f16d, tableaud b6d305e), save tabloio's two 5fe3 provenance goldens, which predate tablo v0.2.1 and which 5b01's implementation regenerates by the owner's ruling of 2026-12-08; the front-end designs move the skipped-key lists in T5, tableaud's internal/web/testdata/skipped-fields.txt in 4a42 and tablotui's internal/source/testdata/skipped-keys.txt in 04c3 once it reads a project at 0.5.0, while whether tabloio's internal/cli/testdata/t17-skipped-keys.txt moves is 5b01's to decide; validate needs the owner reading a project at 0.5.0 through the released tools, at plan T9. | rolled up from `3d4f` Language 0.5 |
| `0d83` | 2026-11-06 | Released as v0.2.1 on 94bc4fb by Release run 42250551696, which publishes six archives for Linux, macOS and Windows on amd64 and arm64 with checksums.txt; the Linux amd64 archive matches its checksum and reports tablo 0.2.1 |  |
| `4f60` | 2026-10-30 | The owner reviews validate in 96864ea and the checks of the figures and of the feel of arrival and of a page pass; on a person's own plan of 67 tasks with 14 subprojects tablotui loads at arrival in 467 ms and with four panes in 558 ms and tableaud serves its first page in 1343 ms and the next five in 668 ms, over A8's 100 ms bound as at the baseline, and this task and the derivation task cite that one reload cost |  |
| `8118` | 2026-10-26 | The owner reviewed validate in 6ad080c and passed the checks that read the diagnostics of the family's own plans beside the plans; tablo validate gives exit 0 on the umbrella with sixteen H3 warnings and four H4 notes, on the four subprojects with their URLs mapped, and the J8 errors four, three, one and none without the mapping, and every located diagnostic names a file its plan holds and a task with a task file |  |
| `27a3` | 2026-10-30 | The owner reviews validate in 96864ea and the checks of the figures and of decision 17 pass; the passes stay sequential and decision 17 stands, and this task and the loader task cite one reload cost, tablotui at arrival in 467 ms and with four panes in 558 ms and tableaud's first page in 1343 ms on a person's own plan of 67 tasks with 14 subprojects |  |
| `dada` | 2026-10-26 | The owner reviewed validate in 6ad080c and passed the checks that read the audit of the tooling plan at detail and provenance beside the plan and the log; the audit gives 32 findings in 12 rows, 16 H3, 4 H4 and 12 sole-review items agreeing with validate, all 21 commits it names exist, every task has a task file, each H3 trailer differs from the junction's model and each H4 commit is the contributor's |  |
| `4091` | 2026-10-26 | The owner reviews validate in 96864ea and the checks of the batch, the walk in tablotui, the export in a browser and tabloio's gates beside the exported page pass; the four views at three levels over every task of a person's own plan and of its 14 subprojects give 762 renderings on 15 plans with none failed, and the export gives 155 pages in 157 files | rolled up from `493e` Structural views |
| `4ed9` | 2026-10-26 | The owner reviewed validate in 6ad080c and passed the checks of the hosted runners (decision 24, the owner having no macOS or Windows computer); the job platforms passes on macos-latest and windows-latest with Git 2.56.0 and 2.56.0.windows.2, the corpus in place included, and its step for a checkout with core.autocrlf on passed in run 40375734974 on both with 264 carriage returns in the CRLF clone's task files and equal outputs (18 H3, 4 H4, 4 J8, exit 1); the v0.2.0 archives match their checksums; no person's own host is proved |  |
| `4b4f` | 2026-10-26 | The owner reviewed validate in 6ad080c and passed the checks that read the conformance report in the CI job summary and from a local run; the CI run on main at 3d0bf2d passes its corpus job and conformance step, and tablo v0.2.0 reads the umbrella's corpus with 120 entries passing, 88 rules confirmed and 137 findings agreeing |  |
| `cdb0` | 2026-10-26 | The owner reviewed validate in 6ad080c and passed the checks that read the tooling plan at 0.4.0 through the front ends; corpus/tooling names b678789, the umbrella validates with no J19, the views draw the nearest person and the co-author, the waiver shows in a brief of a playground since no item of the plan waives its reviewer, and tableaud exports 92 pages |  |
| `3d4f` | 2026-12-08 | Each front end builds and passes on tablo at 0.5.0 by its main (tabloio 77d3972, tablotui 853f16d, tableaud b6d305e), save tabloio's two 5fe3 provenance goldens, which predate tablo v0.2.1 and which 5b01's implementation regenerates by the owner's ruling of 2026-12-08; the front-end designs move the skipped-key lists in T5, tableaud's internal/web/testdata/skipped-fields.txt in 4a42 and tablotui's internal/source/testdata/skipped-keys.txt in 04c3 once it reads a project at 0.5.0, while whether tabloio's internal/cli/testdata/t17-skipped-keys.txt moves is 5b01's to decide; validate needs the owner reading a project at 0.5.0 through the released tools, at plan T9. |  |

Command: `tabloio tableau --ref main --window 1 --level glance`
