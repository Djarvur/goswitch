---
phase: quick-261212-ido
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/config/config.go
  - internal/config/config_test.go
  - internal/report/report.go
  - internal/report/report_test.go
  - internal/session/actor.go
  - internal/session/actor_test.go
  - cmd/goswitchd/main.go
  - docs/CONFIG.md
  - docs/SPEC.md
  - skills/goswitch-config/SKILL.md
autonomous: true
requirements:
  - QUICK-261212-IDO
estimate:
  tokens: 70000
  raw_tokens: 50000
  tasks: 3
  confidence: low

must_haves:
  truths:
    - Нажание report_combo (дефолт ctrl+alt_r) записывает последнюю попытку коррекции одной JSONL-строкой в $XDG_STATE_HOME/goswitch/conversions.log (fallback ~/.local/state/goswitch/conversions.log); текст в поле ввода НЕ меняется — клавиша поглощается (решение 1, log-only)
    - "Запомненный предмет — последняя попытка: выполненная (outcome=done — ступень, направление, задержка, пара до/после) или отказанная (outcome=skipped — слаг причины), с appid на момент попытки, wall-clock временем; пока попыток не было — нажатие no-op с текст-свободной INFO outcome=nothing-to-report (решение 4)"
    - "journald при репорте получает только текст-свободные INFO-строки (combo kind=report; conversion report outcome=…); содержимое буфера в журнал не попадает никогда — JSONL-файл единственная поверхность с текстом, по явному нажатию пользователя (решение 2, D-20 дисциплина сохранена)"
    - "Новый ключ hotkeys.report_combo — дефолт ctrl+alt_r; пустое/отсутствующее значение ВЫКЛЮЧАЕТ биндинг — документы, написанные до появления ключа, грузятся без изменений (форма mode_switch_chord); имя вне закрытой таблицы отвергает весь конфиг (D-33); hot reload подхватывает (решение 3)"
    - "Файл — ленивое создание при первом репорте, каталог 0700, файл 0600, O_APPEND; отказ записи — громкий WARN без паники; нажатие никогда не ждёт I/O (handoff горутиной, бюджет <50 мс соблюдён); ротации нет — задокументировано в CONFIG.md"
    - "SPEC.md §4.1 несёт датированную ревизию в spec-delta стиле (форма блока 2026-09-27 / rev D-55) — новая строка действия + осознанное исключение D-20; CONFIG.md — строка ключа, грамматика, все три примера, приватность; skills/goswitch-config/SKILL.md перегенерирован (golden-тест зелёный) (решение 5)"
    - "Все ворота зелёные — mise run ci (build + vet + golangci-lint + test -race); новых Go-зависимостей нет (только stdlib)"
  artifacts:
    - internal/report/report.go
    - internal/report/report_test.go
    - internal/config/config.go
    - internal/session/actor.go
    - cmd/goswitchd/main.go
    - docs/CONFIG.md
    - docs/SPEC.md
    - skills/goswitch-config/SKILL.md
  key_links:
    - Нажание report_combo (feedKey) ↔ запомненный lastAttempt ↔ report.Writer.Report ↔ conversions.log на диске
    - config.Hotkeys.ReportCombo ↔ session.Options.ReportCombo (applySnapshotBindings, пусто-выключает) ↔ ветка reportCombo в feedKey
    - Таблица ключей docs/CONFIG.md ↔ skills/goswitch-config/SKILL.md (skillgen golden, cmd/skillgen/main_test.go)
    - logCorrectionDone / skipCorrection (все сайты) ↔ rememberAttempt (копия пары + контекст)
---

<objective>
Горячая клавиша «сообщить о неверной конвертации»: настраиваемое сочетание (hotkeys.report_combo, дефолт ctrl+alt_r) записывает пару до/после последней попытки коррекции в отдельный JSONL-журнал ~/.local/state/goswitch/conversions.log — для последующего анализа качества таблиц. Текст в поле ввода не трогается; journald остаётся текст-свободным (D-20); JSONL-файл — явная поверхность согласия пользователя.

Запрос владельца 2026-12-12 (quick 261212-ido). Пять зафиксированных решений: (1) log-only — пара записывается, поле не меняется; (2) пара едет в $XDG_STATE_HOME/goswitch/conversions.log, journald — только текст-свободная INFO-строка; (3) новый ключ замкнутой грамматики, дефолт ctrl+alt_r, пусто = выключено (прецедент mode_switch_chord); (4) предмет — последняя попытка (done или skipped с причиной) с контекстом appid/ступень/направление/время/задержка; попыток не было — no-op с INFO nothing-to-report; (5) SPEC.md §4.1 — датированная ревизия, CONFIG.md — ключ/грамматика/примеры.

Purpose: у владельца появляется машинно-читаемый корпус ошибок конвертации, собираемый одним жестом в момент обнаружения.
Output: internal/report (писатель), ключ конфига + валидация + фолд, актор (захват попытки + ветка клавиши + шов), проводка демона, SPEC/CONFIG/SKILL-доки. Движок, e2e-стенд, трей-меню — нетронуты (директива 6: живых прогонов нет; всё верифицируется юнит-корпусом).
</objective>

<execution_context>
@/home/nil/DiskD/W/Djarvur/goswitch/.zcode/gsd-core/workflows/execute-plan.md
@/home/nil/DiskD/W/Djarvur/goswitch/.zcode/gsd-core/templates/summary.md
</execution_context>

<context>
@docs/CONFIG.md
@docs/SPEC.md

Ключевые швы кода (читать целевыми диапазонами, не целиком — actor.go ~5000 строк):

- internal/hotkey/names.go — ParseBinding, замкнутые таблицы keyNameValues/modifierMasks/keyFamilyMasks, FamilyMask (нажатие не несёт собственный family-бит — held-маска = ModMask &^ FamilyMask). Кейвалы: KeyvalAltR = 0xffea, MaskControl = 1<<2.
- internal/config/config.go — Hotkeys (~117), Defaults() (~272), дефолт-имена defTapKey/defCombo/defModeSwitchChord (~330), Hotkeys.validate() (~370): mode_switch_chord — пусто → nil (выключено), иначе ParseBinding с ошибкой, называющей поле.
- internal/session/actor.go —
  - Options (~699): поля WordLayoutCombo/ModeSwitchChord hotkey.Binding;
  - applySnapshotBindings (~2493): form «имя изменилось → ParseBinding; пусто очищает (mode_switch_chord); не-пустое невалидное держит last-good (D-32)»;
  - feedKey (~3542): flush/release-преамбулы → macrIntercept → ветка word-layout combo (keyval+held) → modeSwitchChord(ev) → switch по клавишам; press-only — release-события возвращаются раньше в handleKeyArrived (~4911);
  - modeSwitchChord (~4210): образец ветки-хорда (нулевая Binding никогда не матчится; fsm.Feed(hotkey.Reset{}); INFO combo kind=…; consume=true);
  - logCorrectionDone (~4961): три сайта вызова — flushLevel1Confirm (~2131), executeSelectionCorrection (~4541), executeLevel2 (~4647) — все ступени лестницы сходятся сюда;
  - skipCorrection (~2387): ~10 сайтов (verify-timeout ~1840, verify-mismatch ~2679, обёртка ~2972, selection-отказы ~4291/~4307, empty-buffer ~4372, refusalReason ~4379, no-engine ~4397, correction-busy ~4579, backspace-cap ~4591); автокоррекция после срабатывания идёт через startRangeCorrection → та же лестница → logCorrectionDone/skipCorrection; abstentions автокоррекции (recordACAbstain) — ДО-коррекционные несобытия, попытками не являются и не записываются (сознательно, в Комментарии к rememberAttempt);
  - acFocusedApp (~3967) — НЕ использовать для захвата: его WARN/DEBUG-семантика автокоррекции не должна звучать на обычных коррекциях;
  - UseClipboard (~1023) — образец мьютекс-шва UseReporter.
- cmd/goswitchd/main.go — newActor (~697): разбор ModeSwitchChord по форме «пусто тихо; ошибка разбора не-пустого → WARN + нулевая Binding, никогда не отказ старта»; SetOptions; AttachConfig/FoldAppliedConfig.
- internal/correct/direction.go — Detect(token) (Dir, ok): латиница → ENtoRU, кириллица → RUtoEN; internal/correct/plan.go — Level (LevelNone/Level1/Level2).
- internal/session/actor_test.go — корпус: wiredActor/wiredActorCaps/typeWord/captureLogs, TestActor_DoubleTapCorrects (~290) — образец драйва полного done-раунда; пакеты тестов внешние (session_test).
- mise.toml — [tasks.ci] = build+vet+lint+test; [tasks.skillgen-regen] = go run ./cmd/skillgen (перегенерирует регион skills/goswitch-config/SKILL.md из таблицы docs/CONFIG.md; golden-тест cmd/skillgen байт-сверяет).
- Директивы 1–6 (AGENTS.md): строгий TDD (red → green → refactor), зелёная итерация (mise run ci), проверки только юнитами на этой машине (директива 6 — никаких живых прогонов/uinput/a11y-проб).

Дизайн-решения (дискреция планировщика, зафиксированы):
- Писатель — новый пакет internal/report, БЕЗ внутренних импортов: Record + ResolvePath + Writer. Синхронная запись (детерминированный корпус); НЕблокирующий handoff живёт в акторе (go sink(snap) под мьютексом не держится — <50 мс тривиально).
- Направление — correct.Detect по исходному токену; строки "en2ru"/"ru2en" (константы в report, маппинг в session). Ступень — int(level) только у done (у refused лестница не ran). Задержка — latency_ms только где была. Пустые поля omitempty: skipped-записи без текста не несут before/after; empty-buffer не несёт и before.
- appid — тихий best-effort capture при завершении попытки: nil-безопасное чтение a.appid.FocusedApp(), ошибка/отсутствие → пустая строка; тихо (не acFocusedApp). Репорт по нажатию в ДРУГОМ приложении всё равно отдаёт appid попытки (предмет — попытка, решение 4).
- Строка Record: ts (wall clock попытки, RFC3339Nano из time.Time), outcome ("done"|"skipped"), reason (слаг, omitempty), level (int, omitempty), dir, app, latency_ms, before, after (текст — иммутабельные string-копии: string([]rune) аллоцирует новую строку, клоны слайсов не нужны).
- Пермишены: каталог 0700 (configDirPerm прецедент mnd), файл 0600; MkdirAll/O_CREATE лениво при первом репорте; существующий файл не перещифровывается.
- Рост файла: без ротации v1 — одна короткая строка (~200–400 Б) на ОСОЗНАННОЕ нажатие, пользовательский темп; тихая потеря согласия при капе хуже роста — задокументировать в CONFIG.md.
- Приоритет в feedKey: reportCombo ПОСЛЕ word-layout combo и mode_switch_chord (запиненные поведения сохраняют приоритет; дефолты ctrl+alt_r vs shift+ctrl_r vs super+space не пересекаются; дублирование имён в документе не валидируется — первый матч выигрывает, зафиксировать в комментарии ветки).
- SetKeys трей-меню (троица tap/combo/chord) НЕ расширяется — меню вне объёма решений.
</context>

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: Ключ hotkeys.report_combo (config) + документация (CONFIG.md, SPEC §4.1, skillgen)</name>
  <files>internal/config/config.go, internal/config/config_test.go, docs/CONFIG.md, docs/SPEC.md, skills/goswitch-config/SKILL.md</files>
  <behavior>
    - TestDefaults: cfg.Hotkeys.ReportCombo == "ctrl+alt_r" (рядом с существующим пином дефолтов).
    - Validate-корпус hotkeys: report_combo "" — валидно (выключено, отсутствующий ключ — тот же исход); "ctrl+alt_r" и любое валидное имя замкнутой таблицы с модификаторами — валидно; неизвестное имя ("ctrl+capsl") — отказ всего конфига, текст ошибки называет hotkeys.report_combo и значение.
    - Существующие отказы (tap_key bare-правило и пр.) — байт-без изменений; строгий декодер не трогается (новое имя поля декодируется само, old-документы дают "" = выключено).
  </behavior>
  <action>
Строгий TDD: сначала падающий корпус в internal/config/config_test.go (behavior выше), затем минимальная реализация, затем ворота.

1. internal/config/config.go: в Hotkeys добавить поле ReportCombo string с тегом yaml:"report_combo" (после ModeSwitchChord); в блок дефолт-имён (~330) добавить const defReportCombo = "ctrl+alt_r" с комментарием о выборе (tap_key shift_r — territory голого тапа; Alt+Shift_L и Super+Space владеет GNOME; word_layout_combo — shift+ctrl_r); Defaults() заполняет ReportCombo: defReportCombo; Hotkeys.validate() — третья ветка БАЙТ-ПО-ФОРМЕ mode_switch_chord (~380): пустое значение → return nil с комментарием-прецедентом (missing-key compatibility: документы до появления ключа грузятся выключенными, никогда дефолт-включёнными — решение 3); иначе hotkey.ParseBinding с fmt.Errorf("hotkeys.report_combo %q: %w", …).
2. docs/CONFIG.md: строка в таблице ключей сразу после hotkeys.mode_switch_chord — тип string, дефолт ctrl+alt_r, словарь «закрытая таблица имён (ниже); пусто = выключено», смысл: «сообщить о неверной конвертации» — последняя попытка коррекции (выполненная или отказанная, с контекстом: приложение, ступень лестницы, направление, время, задержка, пара до/после) дописывается одной JSONL-строкой в $XDG_STATE_HOME/goswitch/conversions.log (fallback ~/.local/state/goswitch/conversions.log); текст в поле ввода НЕ трогается. Раздел «Имена привязок»: в перечне «модификаторы допустимы только в …» добавить report_combo. Нюанс-абзац про mode_switch_chord расширить: documents до появления report_combo грузятся с сочетанием ВЫКЛЮЧЕННЫМ — то же правило. Все ТРИ полных YAML-примера получить report_combo: ctrl+alt_r (строка после mode_switch_chord). Раздел «Приватность»: новый абзац — conversions.log это явная поверхность согласия (одна строка на нажатие: пара до/после + контекст; пермишены 0700/0600); журнал демона (journald) при этом остаётся текст-свободным — D-20 дисциплина не ослаблена; файл не ротируется (осознанный отказ v1: одна короткая строка на осознанное нажатие, пользовательский темп; ротация появится решением владельца, не молча).
3. docs/SPEC.md §4.1: после существующего блока 2026-09-27 добавить датированный комментарий-ревизию в той же форме (решение владельца 2026-12-12, quick 261212-ido): новая строка действия таблицы — «Сообщить о неверной конвертации (log-only: записать последнюю пару в conversions.log) | Ctrl+RightAlt»; семантика log-only (текст не трогается); осознанное исключение D-20: содержимое буфера попадает ТОЛЬКО в JSONL-файл XDG state home по явному нажатию пользователя (нажатие = согласие), журнал демона текст-свободен. Саму таблицу §4.1 дополнить этой строкой действия.
4. mise run skillgen-regen: перегенерировать регион skills/goswitch-config/SKILL.md из обновлённой таблицы docs/CONFIG.md (golden-тест cmd/skillgen байт-сверяет — правка SKILL.md вручную запрещена, только регенератором).
  </action>
  <verify>
    <automated>go test -race -count=1 ./internal/config/ ./cmd/skillgen/ && mise run ci</automated>
  </verify>
  <done>Корпус config зелёный: дефолт пиннут, пусто-выключено и отказ с именем поля проверены; golden-тест skillgen зелёный (SKILL.md синхронен с CONFIG.md); mise run ci зелёный (build + vet + lint + test -race); go.mod не изменился (mise run tidy-diff чист).</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: internal/report — Record + ResolvePath + JSONL-писатель</name>
  <files>internal/report/report.go, internal/report/report_test.go</files>
  <behavior>
    - ResolvePath: XDG_STATE_HOME задан (t.Setenv) → путь <XDG>/goswitch/conversions.log; XDG пуст + HOME задан → <HOME>/.local/state/goswitch/conversions.log; оба пусты → "" (неразрешимая среда).
    - Writer.Report на temp-пути: первая запись создаёт каталог (0700) и файл (0600 — os.Stat-пин); строка = один JSON-объект + \n; поля ts/outcome/reason/level/dir/app/latency_ms/before/after — omitempty (запись done несёт before/after/level/dir; skipped-без-текста — только ts/outcome/reason); чтение строки обратно json.Unmarshal сравнивает поля.
    - Вторая запись ДОПИСЫВАЕТСЯ (O_APPEND): две строки, порядок сохранён.
    - Отказ (путь под обычным файлом — MkdirAll невозможен): WARN в журнале (capture-форма с slog.SetDefault+буфером), паники нет, последующий вызов с валидным путём жив.
    - Пустой путь: WARN «conversion report disabled», записи нет, паники нет.
  </behavior>
  <action>
Строгий TDD: сначала падающий internal/report/report_test.go (behavior выше; table-style, t.TempDir + t.Setenv; capture журнала — свой syncBuffer + slog.SetDefault, форма captureLogs акторного корпуса), затем реализация.

1. Package internal/report — package-комментарий (строгий lint default:all требует doc-comments на пакете и каждом экспортированном символе). Импорты только stdlib: os, encoding/json, log/slog, path/filepath, sync, time. Новых зависимостей НЕТ.
2. type Record struct с json-тегами: TS time.Time json:"ts"; Outcome string json:"outcome"; Reason string json:"reason,omitempty"; Level int json:"level,omitempty"; Dir string json:"dir,omitempty"; App string json:"app,omitempty"; LatencyMS int64 json:"latency_ms,omitempty"; Before string json:"before,omitempty"; After string json:"after,omitempty". Константы DirEnRu = "en2ru", DirRuEn = "ru2en" (строки-значения направления; маппинг correct.Detect живёт в session — report внутренних импортов не держит).
3. func ResolvePath() string: os.Getenv("XDG_STATE_HOME"); непустой → filepath.Join(v, "goswitch", "conversions.log"); иначе os.UserHomeDir() (ошибка/пусто → "") + ".local/state/goswitch/conversions.log".
4. type Writer struct с path string и sync.Once; func New(path string) *Writer; func (w *Writer) Report(rec Record): под once при первом вызове os.MkdirAll(filepath.Dir(path), reportDirPerm) (const reportDirPerm = 0o700 — именованная константа с комментарием, форма configDirPerm/mnd); path == "" → slog.Warn("conversion report disabled") и return; os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, reportFilePerm) (const reportFilePerm = 0o600 — файл несёт содержимое буфера, приватность по умолчанию); json.Marshal(rec) + '\n', Write, Close; ЛЮБАЯ ошибка на любом шаге → slog.Warn("conversion report write failed", "error", err) — громко, никогда не паника, запись отброшена, вызов завершён (решение 2: файл — поверхность согласия; журнал — только исход, без содержимого).
5. Синхронная запись — осознанное решение: НЕблокирующий handoff делает актор (Task 3, go sink(snap)); Writer остаётся синхронным и детерминированным для корпуса и сам сериализует параллельные аппенды (каждый Report — свой open/append/close под once-каталогом).
  </action>
  <verify>
    <automated>go test -race -count=1 ./internal/report/ && mise run ci</automated>
  </verify>
  <done>Корпус report зелёный: путь-разрешение, omitempty-форма, дописывание, пермишены 0700/0600, обе отказ-ветки (WARN без паники) пиннуты; mise run ci зелёный; go.mod/go.sum не изменились.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 3: Актор — захват попытки, ветка report_combo, шов UseReporter + проводка демона</name>
  <files>internal/session/actor.go, internal/session/actor_test.go, cmd/goswitchd/main.go</files>
  <behavior>
    - Done-захват + репорт: полный done-раунд (форма TestActor_DoubleTapCorrects: wiredActor, typeWord, Require-ответ SetSurroundingText, завершение) с UseAppid-двойником "org.test.App" и UseReporter(канал) ДО завершения; затем HandleKey(EngineEvent{Keyval: hotkey.KeyvalAltR, Mods: engine.MaskControl}) → consume=true; ровно одна Record: outcome=done, before/after = пара раунда, level=1, dir=en2ru, app=org.test.App, latency_ms>=0, ts не нулевой; журнал содержит текст-свободные INFO (combo kind=report; conversion report outcome=logged) и НЕ содержит текста пары (пин D-20).
    - Копия: после done продолжить набор в буфер — следующая Record байт-та же (string-копии иммутабельны).
    - Skipped-захват: пустой буфер, двойной тап → skipCorrection(empty-buffer); репорт → outcome=skipped, reason=empty-buffer, before/after отсутствуют (omitempty).
    - Nothing-to-report: свежий актор + UseReporter, нажатие → consume=true, канал пуст, INFO outcome=nothing-to-report.
    - Выключено: SetOptions без ReportCombo (нулевая Binding) → ctrl+alt_r транзитом (consume=false), канал пуст, INFO combo kind=report нет.
    - Hot reload: Options с биндингом, затем снапшот документа с report_combo "" через AttachConfig-фолд → нажатие транзитом (пусто очищает — форма mode_switch_chord); снапшот с невалидным не-пустым именем держит last-good.
  </behavior>
  <action>
Строгий TDD: сначала падающий TestReport*-корпус в internal/session/actor_test.go (behavior выше; sink — goroutine-free канал через UseReporter(func(report.Record)); appid-двойник через UseAppid), затем реализация.

1. internal/session/actor.go:
   - Импорт internal/report (без цикла: report внутренних импортов не держит). Поля актора рядом с chordName (~366): reportComboName string, lastAttempt report.Record, hasAttempt bool, reportSink func(report.Record).
   - UseReporter(fn func(report.Record)) — мьютекс-шов, форма UseClipboard (~1023).
   - rememberAttempt(rec report.Record) — единая точка под мьютексом: a.lastAttempt = rec; a.hasAttempt = true. Комментарий: abstentions автокоррекции (recordACAbstain) НЕ записываются — это до-коррекционные несобытия, пользователь ничего не предпринимал; предметом никогда не становится несостоявшаяся попытка (решение 4).
   - logCorrectionDone (~4961): после существующего логгинга — rememberAttempt(report.Record{TS: time.Now(), Outcome: "done", Level: int(level), Dir: направление, App: тихий appid, LatencyMS: latency.Milliseconds(), Before: string(token), After: string(converted)}). Направление: correct.Detect(token); ENtoRU → report.DirEnRu, RUtoEN → report.DirRuEn, иначе пусто. string([]rune) аллоцирует иммутабельную копию — дополнительного клонирования не нужно. Тихий appid: приватный акцессор (nil-безопасное чтение a.appid.FocusedApp(), ошибка → пустая строка, тихо) — сознательно НЕ acFocusedApp: его WARN/DEBUG-семантика автокоррекции не должна звучать на обычных коррекциях.
   - skipCorrection (~2387): расширить сигнатуру до (reason string, before, converted []rune, latency time.Duration); счётчики и INFO-строка — байт-как сегодня; плюс rememberAttempt(report.Record{TS: time.Now(), Outcome: "skipped", Reason: reason, App: тихий appid, LatencyMS: latency.Milliseconds(), Before: string(before), After: string(converted)} + направление из Detect(before) при непустом before). Все ~10 сайтов обновить механически: текст передают сайты, у которых он в скоупе — rng.token у refusalReason/no-engine/backspace-cap (~4291/4379/4397/4591), selection-руны у selection-отказов (~4291/4307), verify-сайты (~1840/2679) — локалы token/converted из pending ДО resolvePending; nil-тройки и нулевая задержка — где текста нет (empty-buffer ~4372, correction-busy ~4579, обёртка ~2972 и прочие по факту скоупа). Поведение отказов не меняется — только захват.
   - Options (~699): поле ReportCombo hotkey.Binding (после ModeSwitchChord).
   - applySnapshotBindings (~2493): третья ветка report_combo байт-по-форме mode_switch_chord: имя изменилось → пусто очищает a.opts.ReportCombo = hotkey.Binding{} и reportComboName; не-пустое валидное — фолд; не-пустое невалидное держит last-good (D-32).
   - feedKey (~3542): после блока modeSwitchChord, ДО switch по клавишам — if a.reportCombo(ev) { return true }. Новый метод reportCombo(ev engine.EngineEvent) bool — форма modeSwitchChord: нулевая Binding → false; keyval-матч + held-маска (ModMask &^ FamilyMask); a.fsm.Feed(hotkey.Reset{}, a.elapsed()) — серия тапов умирает, как у хорда; slog.Info("combo", "kind", "report") — текст-свободно; ветка размещена ПОСЛЕ запиненных веток (комбо и хорд сохраняют приоритет; комментарий фиксирует: дубли имён в документе не валидируются, первый матч выигрывает). Handoff внутри ветки: если !a.hasAttempt → slog.Info("conversion report", "outcome", "nothing-to-report") (решение 4); иначе snap := a.lastAttempt; если a.reportSink != nil → sink := a.reportSink; go sink(snap); slog.Info("conversion report", "outcome", "logged"). Горутина владеет snap (иммутабельные string-поля); ключевой путь не ждёт I/O — бюджет <50 мс соблюдён конструктивно; Writer сериализует параллельные аппенды сам. nil sink при живой попытке — дегенерат невиданного корпуса (тесты всегда ставят шов, прод-проводка всегда ставит): потребить молча без второй INFO; панико-безопасность — Writer паниковать не умеет (все пути проверены, Task 2).
   - SetKeys/SetMenuSync НЕ трогаются.
2. cmd/goswitchd/main.go newActor (~697): разбор cfg.Hotkeys.ReportCombo по форме ModeSwitchChord — пустое значение → нулевая Binding тихо (выключено — валидное состояние, не ошибка); ошибка разбора не-пустого → WARN "report combo disabled" + нулевая Binding, никогда не отказ старта; поле ReportCombo: binding в SetOptions; писатель: rw := report.New(report.ResolvePath()) и actor.UseReporter(rw.Report) сразу после SetOptions (до AttachConfig/FoldAppliedConfig — фолд первого снапшота может только переопределить биндинг, шов стоит всегда). ResolvePath "" в дегенератной среде → Writer в disabled-режиме (WARN на каждое нажатие — поведение Task 2).
3. Green: корпус TestReport* зелёный; весь session-корпус без регрессий (skipCorrection-сигнатура задевает только внутренние вызовы — внешний пакет session_test её не звал).
  </action>
  <verify>
    <automated>go test -race -count=1 -run 'TestReport' ./internal/session/ && go test -race -count=1 ./internal/session/ ./cmd/goswitchd/ && mise run ci</automated>
  </verify>
  <done>Репорт-корпус зелёный (все шесть behavior-строк); существующий корпус session/goswitchd без регрессий; consume=true на press репорт-клавиши и transit при выключенном биндинге пиннуты; journald-пин: текст пары отсутствует в журнале, INFO-исходы присутствуют; mise run ci зелёный; новых зависимостей нет.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| поле ввода → память демона | before/after пары (могут быть паролями) впервые удерживаются в памяти демона дольше одного раунда |
| память демона → conversions.log | текст покидает процесс по явному нажатию пользователя |
| конфиг → биндинг | имя сочетания — недоверенный ввод документа |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-QID-01 | Information disclosure | conversions.log | high | mitigate | файл 0600 в каталоге 0700 XDG state home; текст пишется ТОЛЬКО по явному нажатию (решение 1/2); journald остаётся текст-свободным — D-20 пин в корпусе Task 3; SPEC-ревизия документирует согласие |
| T-QID-02 | DoS (рост файла) | conversions.log | low | accept | одна короткая строка на осознанное нажатие, пользовательский темп; ротации нет v1 — выбор и обоснование задокументированы в CONFIG.md (тихая потеря согласия при капе хуже роста) |
| T-QID-03 | Tampering/DoS через конфиг | hotkeys.report_combo | medium | mitigate | замкнутая таблица имён: ParseBinding в validate, невалидное имя отвергает весь документ (D-33); пусто = выключено; битый fold держит last-good |
| T-QID-04 | DoS (блок ключевого пути) | feedKey reportCombo | medium | mitigate | ветка не делает I/O: иммутабельный снапшот + go sink(snap); Writer синхронный, но вне ключевого пути; корпус пинит consume без записи при отказе writer |
| T-QID-SC | Tampering | go.mod (новые пакеты) | high | mitigate | новых зависимостей НЕТ — только stdlib; mise run tidy-diff в воротах каждой задачи |
</threat_model>

<verification>
- mise run ci зелёный на каждом шаге (директива 2): build + vet + golangci-lint (strict) + go test -race -count=1 ./...
- mise run tidy-diff чист — go.mod/go.sum не тронуты (constraint: без новых зависимостей).
- Golden skillgen: go test ./cmd/skillgen/ — SKILL.md синхронен с таблицей CONFIG.md.
- Реплей-дисциплина не требуется (нет журнальных рядов — фича новая; корпус юнитовый).
- Директива 6: живых прогонов нет — вся верификация юнитами на этой машине; живая приёмка на ВМ — за владельцем вне этой задачи.
</verification>

<success_criteria>
- ctrl+alt_r после done-раунда дописывает одну JSONL-строку (пара до/после + appid/level/dir/ts/latency) в $XDG_STATE_HOME/goswitch/conversions.log; поле ввода не меняется; consume=true.
- skipped-попытка запоминается с reason; nothing-to-report при пустой памяти; выключенный биндинг транзитом; пустое значение в документе выключает живой биндинг.
- journald текст-свободен во всех ветках (INFO-исходы только); D-20 пин в корпусе зелёный.
- SPEC.md §4.1 — датированная ревизия + строка действия; CONFIG.md — ключ/грамматика/примеры/приватность/без-ротации; SKILL.md перегенерирован.
- mise run ci + tidy-diff зелёные; ветка/PR по конвенциям репозитория.
</success_criteria>

<output>
Создать .planning/quick/261212-ido-add-a-report-wrong-conversion-hotkey-a-c/261212-ido-SUMMARY.md по завершении (артефакты-доки SUMMARY/STATE коммитит оркестратор; SPEC.md/CONFIG.md/SKILL.md — продуктовые доки, входят в коммиты исполнителя).
</output>
