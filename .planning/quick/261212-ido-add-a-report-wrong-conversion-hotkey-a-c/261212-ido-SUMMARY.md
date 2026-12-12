---
phase: quick-261212-ido
plan: 01
subsystem: session, config, report, docs
tags: [hotkeys, report-combo, conversions-log, jsonl, privacy, d-20, config-schema, skillgen]
requires: [hotkey.ParseBinding closed tables, correct.Detect, session actor seams (UseClipboard form), config strict decoder, skillgen golden]
provides:
  - hotkeys.report_combo (дефолт ctrl+alt_r, пусто = выключено) — ключ конфига + валидация + hot-reload фолд
  - internal/report — Record + ResolvePath + синхронный JSONL-писатель conversions.log (0700/0600, WARN-отказы)
  - актор: захват последней попытки (done/skipped) + ветка report_combo в feedKey + шов UseReporter
  - проводка демона: парсинг report_combo + report.New(report.ResolvePath()) в UseReporter
  - SPEC §4.1 датированная ревизия 2026-12-12 (log-only + осознанное исключение D-20); CONFIG.md ключ/грамматика/примеры/приватность; SKILL.md перегенерирован
affects: [tray menu SetKeys — сознательно НЕ расширен (вне объёма решений), e2e-стенд — не задет]
tech-stack:
  added: []            # новых зависимостей НЕТ — только stdlib (tidy-diff зелёный)
  patterns: [mutex-seam (UseReporter ← UseClipboard), empty-disables fold (← mode_switch_chord), lazy MkdirAll+O_APPEND JSONL, goroutine handoff off the keypress]
key-files:
  created: [internal/report/report.go, internal/report/report_test.go]
  modified: [internal/config/config.go, internal/config/config_test.go, internal/session/actor.go, internal/session/actor_test.go, cmd/goswitchd/main.go, docs/CONFIG.md, docs/SPEC.md, skills/goswitch-config/SKILL.md]
decisions:
  - дефолт ctrl+alt_r: shift_r — территория голого тапа, Alt+Shift_L и Super+Space владеет GNOME, shift+ctrl_r — word-комбо
  - пустое/отсутствующее значение ВЫКЛЮЧАЕТ биндинг (прецедент mode_switch_chord missing-key compatibility, решение 3)
  - синхронный Writer + асинхронный handoff в акторе (go sink(snap) — ключевой путь без I/O, <50 мс конструктивно)
  - string([]rune) — иммутабельные копии пары; abstentions автокоррекции попытками НЕ записываются (до-коррекционные несобытия)
  - appid — тихий quietFocusedApp (nil-безопасно, без WARN), сознательно НЕ acFocusedApp
  - репорт-ветка в feedKey ПОСЛЕ запиненных веток (первый матч выигрывает — комментарий-контракт в коде)
metrics:
  duration: 22 min
  completed: 2026-12-12
status: complete
actuals:
  tokens: 16326      # chars/4 over the realized diff (65307 chars)
  tasks: 3
  commits: 3
plan_head_before: 133a1d688f57e9975e8b730cf0642533883b4439
---

# Quick Task 261212-ido: Report Wrong-Conversion Hotkey Summary

Hotkey «сообщить о неверной конвертации» (hotkeys.report_combo, дефолт ctrl+alt_r): нажатие дописывает последнюю попытку коррекции (done — ступень/направление/задержка/пара до-после; skipped — слаг причины; appid + wall-clock) одной JSONL-строкой в $XDG_STATE_HOME/goswitch/conversions.log — log-only, поле не меняется, journald остаётся текст-свободным (D-20); JSONL-файл — явная поверхность согласия (0700/0600).

## Tasks Completed

| # | Task | Commit | Key changes |
|---|------|--------|-------------|
| 1 | Ключ report_combo (config) + документация | 463c7d8 | Hotkeys.ReportCombo + validate (пусто = выключено, D-33 отказ с именем поля и значением), дефолт-константа; CONFIG.md (строка таблицы, грамматика модификаторов, нюанс missing-key, 4 YAML-примера, абзац приватности); SPEC §4.1 — датированная ревизия 2026-12-12 + строка действия; SKILL.md перегенерирован (mise run skillgen-regen, golden зелёный) |
| 2 | internal/report — Record + ResolvePath + JSONL-писатель | 3ece5cc | Record (ts/outcome/reason/level/dir/app/latency_ms/before/after, omitempty), DirEnRu/DirRuEn; ResolvePath (XDG → ~/.local/state → "" = disabled); Writer — ленивый MkdirAll 0700 (once) + O_APPEND\|O_CREATE 0600 на каждый Report, любой отказ — громкий WARN без паники, пустой путь — «conversion report disabled»; корпус: путь ×3, пермишены, omitempty-форма, дописывание, обе отказ-ветки с no-panic гвардами |
| 3 | Актор: захват попытки + ветка report_combo + шов + проводка | 24f4f29 | lastAttempt/hasAttempt/reportSink + UseReporter; rememberAttempt — единая точка записи (abstentions НЕ записываются); logCorrectionDone помнит done-попытку; skipCorrection(reason, before, converted, latency) — все 10 сайтов; quietFocusedApp; feedKey-ветка reportCombo (consume + Reset серии + go sink(snap) + текст-свободные INFO); applySnapshotBindings — третья ветка EMPTY-DISABLES; main.go — парсинг (пусто тихо, невалидно WARN + нулевая Binding) + UseReporter(report.New(report.ResolvePath()).Report) до AttachConfig; корпус TestReport_* — 6 behavior-строк |

## Verification

- `mise run ci` (build + vet + golangci-lint strict + go test -race -count=1 ./...) — зелёный после каждой задачи (директива 2).
- `mise run tidy-diff` — чистый после каждой задачи: go.mod/go.sum не тронуты, новых зависимостей нет (T-QID-SC).
- `go test ./cmd/skillgen/` — golden зелёный, SKILL.md синхронен с таблицей CONFIG.md.
- Строгий TDD: каждая задача red → green → refactor; RED-свидетельства — compile-fail на отсутствующее поле/пакет/метод.
- Директива 6 соблюдена: живых прогонов/uinput/a11y-проб нет — вся верификация юнит-корпусом на этой машине; живая приёмка на ВМ — за владельцем.

## Deviations from Plan

**1. [Rule 3 - Blocking fix] mise-окружение: PATH резолвил системный go 1.27.3 при GOROOT от mise go 1.23.12**
- **Found during:** Task 1 (первый прогон ворот)
- **Issue:** задача mise (`go build ./...`) получала `GOROOT=~/.local/share/mise/installs/go/1.23.12`, но `go` резолвился из `/usr/local/go/bin` (1.27.3) — «compile: version go1.23.12 does not match go tool version go1.27.3», все ворота красные до всякой правки кода.
- **Fix:** ворота запускаются с PATH, очищенным от `/usr/local/go/bin` (`env PATH=<без /usr/local/go/bin> mise run ci`) — задача получает запиненный mise-инструмент 1.23.12 целиком. Имена ворот не менялись; в код и mise.toml правок не вносилось (чужой конфиг машины, не проекта).
- **Files modified:** нет (среда вызова)

**2. [Rule 1 - Bug-форма] config validate: пусто-ветка хорда перестроена с раннего `return nil` на guard**
- **Found during:** Task 1 (реализация)
- **Issue:** дословно-«байт-по-форме» третья ветка после `if h.ModeSwitchChord == "" { return nil }` была бы мёртвым кодом при пустой хорде (early return до report_combo-проверки).
- **Fix:** guard-форма `if h.ModeSwitchChord != "" { … }` с сохранением комментария-прецедента и явным комментарием о причине перестройки; поведение существующих отказов байт-без изменений (корпус зелёный).
- **Files modified:** internal/config/config.go

**3. [Doc-count] «Все ТРИ полных YAML-примера» — в CONFIG.md их ЧЕТЫРЕ**
- **Found during:** Task 1 (доки)
- **Issue:** план называл три полных YAML-примера; в файле четыре (полный/MACR/autocorrect/a11y).
- **Fix:** report_combo добавлен во ВСЕ четыре (интенция плана — «все полные примеры»); replace_all одной строкой, диф аккуратный (+4 строки).
- **Files modified:** docs/CONFIG.md

**4. [Test-form] Hot-reload порядок фолдов: live → invalid (last-good держит) → "" (очищает)**
- **Found during:** Task 3 (RED→GREEN)
- **Issue:** черновой порядок «"" → invalid» ожидал last-good после явной очистки — но после "" last-good-биндинга НЕ существует (fold честно очистил), invalid честно держит нулевое состояние; ожидание теста было ошибочным, не код.
- **Fix:** порядок переупорядочен (семантика фолда байт-идентична форме mode_switch_chord; комментарий в тесте фиксирует, что invalid-после-"" держит именно очищенное состояние).
- **Files modified:** internal/session/actor_test.go

**5. [Test-form] Репорт-корпус ставит SetOptions{ReportCombo: reportChord()} — wiredActor даёт нулевые Options**
- **Found during:** Task 3 (RED→GREEN)
- **Issue:** прод-демон всегда кормит дефолт из config.Defaults через newActor; тестовый wiredActor — нет, поэтому четыре behavior-строки («нажатие потребляет») без явного биндинга транзитят.
- **Fix:** хелпер reportChord() — литерал Binding (прецедент superSpaceChord), SetOptions в четырёх тестах; тест DisabledBindingTransits сознательно остался на нулевых Options.
- **Files modified:** internal/session/actor_test.go

## Known Stubs

None — все behavior-строки реализованы и запинены; grep по TODO/FIXME/placeholder по дифу чист.

## Auth Gates

None.

## Threat Model Posture

- T-QID-01 (information disclosure): файл 0600 в каталоге 0700; текст пишется ТОЛЬКО по явному нажатию; journald-пин «текста пары нет в журнале» — зелёный тест (TestReport_DoneAttemptLogged); SPEC-ревизия документирует согласие — mitigated.
- T-QID-02 (рост файла): без ротации v1 — решение и обоснование задокументированы в CONFIG.md («Ротация появится решением владельца, не молча») — accepted.
- T-QID-03 (tampering через конфиг): замкнутая таблица, ParseBinding в validate, невалидное имя отвергает весь документ; пусто = выключено; битый fold держит last-green (TestReport_HotReloadFolds) — mitigated.
- T-QID-04 (блок ключевого пути): ветка reportCombo не делает I/O — иммутабельный снапшот + `go sink(snap)`; Writer синхронный, но вне ключевого пути — mitigated.
- T-QID-SC: go.mod/go.sum не тронуты (mise run tidy-diff зелёный ×3) — mitigated.

## Environment Note

Ворота mise запускались с PATH без `/usr/local/go/bin` (см. отклонение 1) — на машинах, где mise-Go стоит впереди системного, обычный `mise run ci` эквивалентен.

## Self-Check: PASSED

- Files: internal/report/{report.go,report_test.go}, internal/config/config.go, internal/session/actor.go, internal/session/actor_test.go, cmd/goswitchd/main.go, docs/CONFIG.md, docs/SPEC.md, skills/goswitch-config/SKILL.md — все на диске.
- Commits: 463c7d8, 3ece5cc, 24f4f29 — все в git log ветки quick/261212-report-conversion-log.
- Gates: mise run ci + tidy-diff зелёные на финальном HEAD.
