---
gsd_state_version: "1.0"
milestone: v1.2
status: Awaiting next milestone
stopped_at: "v1.2: веха закрыта и заархивирована (PR #28, 4044ff8); релиз v1.2.0 опубликован 2026-11-06; next: /gsd-new-milestone"
last_updated: "2026-12-12T10:47:48.614Z"
last_activity: 2026-11-08
last_activity_desc: Quick task 261108-qwa — linux/arm64 в релизных бинарниках (goreleaser + README RU/EN)
state_head: 24f4f29f5520fbd0391c1a592ddf87df859b79a1
milestone_name: Терминалы и видимость приложений
current_phase: 13
current_phase_name: A11Y — рецепты Telegram/ZCode
progress:
  total_phases: 5
  completed_phases: 5
  total_plans: 27
  completed_plans: 27
  percent: 100
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-10-31)

**Core value:** По горячей клавише исправить текст, набранный не в той раскладке (EN↔RU), в любом поле ввода GNOME Wayland — через IBus engine, без root и без конфликтов с ремапперами (keyd/xremap).
**Current focus:** Phase 13 — A11Y — рецепты Telegram/ZCode

## Current Position

Phase: Milestone v1.2 complete
Plan: —
Status: Awaiting next milestone
Last activity: 2026-12-12 - Completed quick task 261212-ido: Хоткей report_combo — запись последней конвертации было/стало в JSONL-лог

## Performance Metrics

**Velocity (наследие v1.0.0):**

- Total plans completed: 61 (8 фаз вехи v1.0.0, 2026-09-10..2026-10-08)
- Веха v1.2: 0 plans

**Per-Plan Metrics:**

| Plan | Duration | Tasks | Files |
|------|----------|-------|-------|
| Phase 09 P01 | 10 min | 2 tasks | 2 files |
| Phase 10 P01 | 37min | 3 tasks | 1 files |
| Phase 10 P02 | 28min | 3 tasks | 13 files |
| Phase 10 P03 | 31min | 2 tasks | 2 files |
| Phase 10 P04 | 39min | 3 tasks | 5 files |
| Phase 10 P05 | 102min | 3 tasks | 12 files |
| Phase 10 P06 | 67min | 3 tasks | 8 files |
| Phase 10 P07 | 150min | 3 tasks | 13 files |
| Phase 10 P08 | 141min | 2 tasks | 13 files |
| Phase 10 P09 | 8min | 2 tasks | 2 files |
| Phase 10 P10 | 48min | 2 tasks | 5 files |
| Phase 10 P11 | 52min | 3 tasks | 5 files |
| Phase 10 P12 | 18min | 3 tasks | 2 files |
| Phase 10 P13 | 48min | 3 tasks | 17 files |
| Phase 10 P16 | 18min | 3 tasks | 7 files |
| Phase 10 P17 | 54min | 3 tasks | 10 files |
| Phase 10 P18 | 25min | 3 tasks | 4 files |
| Phase 10 P17 | 74m | 7 tasks | 9 files |
| Phase 09 P02 | 4d live arc (2026-10-08..12) + close-out | 2 tasks | 28 files |
| Phase 11 P01 | 51min | 2 tasks | 6 files |
| Phase 11 P03 | 34min | 2 tasks | 5 files |
| Phase 11 P02 | 46min | 3 tasks | 9 files |
| Phase 11 P04 | 30min | 2 tasks | 4 files |
| Phase 11 P05 | 85min | 2 tasks | 11 files |
| Phase 13 P01 | 138min | 3 tasks | 3 files |
| Phase 13 P02 | 31min | 3 tasks | 1 files |
| Phase 13 P03 | 12min | 2 tasks | 3 files |

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- Roadmap v1.2 (spike-first, research SUMMARY): Фаза 9 = spec-delta D-55 + ADR-008 + живой capability-спайк (фикс TERM-01 включён, TERM-04-вето в SPEC до кода, A11Y-зонд рано/параллельно) → слово (10) → MENU (11, независима, полные in-repo прецеденты) → строка (12, feasibility-gated kill-критерием) → A11Y-рецепты (13, демон не меняется)
- Read channel per-terminal: VTE не имеет keyboard-selection (source-verified) — слово через собственный буфер нажатий демона; wezterm — CopyMode-рецепт + wl-paste --primary; запись ВСЕГДА N×BackSpace + commit_text (никогда commit-over-selection, никогда paste, CLIPBOARD байт-нетронут)
- Telegram snap структурно AppArmor-блокирован для входящих AT-SPI (живая проба 2026-10-08) — решение владельца (unconfined tarball/flatpak vs демон-fallback) гейтит планирование Фазы 13
- Конвенции всех фаз вехи: строгий TDD (red→green→refactor), зелёная итерация (build / test -race / golangci-lint), mise-задачи (не make), golangci-lint с первой фазы, spec-delta до кода (D-55), изменения через PR в защищённый main, go-ultimate skill
- [Phase 09]: Вето автокоррекции в терминалах живёт в точке армирования (роль AT-SPI 60, проверка ДО детектора), не в apps_blocklist; двухразрешительная модель и транспорт терминалов закреплены SPEC rev D-55 в §4.3/§4.4/§5/§7.2/§11 — Спека прежде кода (D-55); формулировка через blocklist противоречила бы D-53 «blocklist не может исключить невидимое»; TERM-04 инвариант дословно из 09-RESEARCH
- [Phase 09]: ADR-008 «Терминальный транспорт» создан Proposed: D1–D7 с пустыми Evidence-ячейками-плейсхолдерами журнала adr-008-spike-log.md; заполняет только живой спайк (09-02), Accepted ставит 09-03 — Anti-Pattern «фикс из issue-tracker'а»: апстрим-факты (20240203 последний тег, ловушки #5125/#1772/#4615) упомянуты без веб-ссылок; grep-гейт отсутствия ссылок зелёный
- [Phase 10]: Терминальный класс — один шов classifyTerminal на двух потребителей: вето D-55 в точке армирования (после blocklist, до detect.Check) и терминальный конвейер 10-04; роль 60 запрашивается в момент решения под autoRoleTimeout, verify-dead учится на истёкшем verify-бюджете при живом контексте — План предписывал вето ДО детектора независимо от наблюдаемости identity; confirm-стадия де-факто держала ролевое решение с эпохи ADR-007 — перенос в autoCorrectBoundary делает инвариант буквальным, а confirm остаётся вторым поясом
- [Phase 10]: Терминальная ветка записи: OQ 1 unified — весь терминальный класс (роль 60/паттерн/verify-dead) идёт в чанкированный level-2 (≤8, перечек ctxEpoch между чанками), pending-машина ADR-004 для терминалов не существует — Единый канал — буква TERM-02 и ADR-008 D3/D4; жертвуется работающий level-1 путь VTE: середина строки VTE защищается на уровне буфера, не поля; разъезд вето D-55 и конвейера записи невозможен (один шов classifyTerminal)
- [Phase 10]: Середина строки — OQ 2 contract (D7): буфер-доверие только для флоу «набор сразу в позицию курсора», «стрелки → набор» вне защиты честно; poison-флаг и primary-read НЕ ставились, Primary остаётся примитивом без потребителя; граница зафиксирована в docs/CONFIG.md, амендмент ADR-008 — 10-06 — Вердикты владельца 2026-10-12 из checkpoint'а применены дословно; контрактная граница — не настраиваемый режим: отдельного выключателя нет
- [Phase 10]: A2 ответен живым рядом 10-05: тесный бурст ForwardKeyEvent+CommitText переставляется в VTE (форварды стоят в GDK-очереди клиента, коммит синхронен; живой hex «ghbdtn»→«ghприв») — executeLevel2 пакирован (sleep 20ms перед каждой эмиссией), wire-порядок и чанк-геометрия не тронуты, после фикса ряды байт-точные
- [Phase 10]: Наблюдатель a11y демона регистрирует собственный интерес в at-spi реестре (RegisterEvent Object:state-changed) — мосты GTK эмитят фокус-события только при живой регистрации (0→153 StateChanged в живой пробе); raw bus match слеп на голом столе, отказ регистрации честно валит Start
- [Phase 10]: Plan 10-07: флап-окно стирания verifyDead — внутренняя константа 10 мс с журнальным происхождением (пары 1–3 мс, 16:20:05), не конфиг-ключ; Reset и синтетика флипа стирают немедленно, ctxEpoch/HardReset семантика 10-04 байт-неизменна
- [Phase 10]: Plan 10-07: дефолтный identity-якорь [gnome-terminal, wezterm] едет И нормализацией config.Load (nil→якорь, явный [] — opt-out), И в Defaults() (no-file демон классифицирует идентично); якорь доезжает существующим applySnapshot-фолдом, шов не правился
- [Phase 10]: Plan 10-07: role-диагностика громкая и липкая — счётчик ошибок эпизода в status (ac_role_errors=, обнуляется здоровым ответом :2741-семантикой), WARN с окном переармивания 30 мин (происхождение: эпизод 11:00:16 молчал весь день)
- [Phase 10]: Plan 10-07: встроенная форма terminal-silent-repin (term-negative-witnesses) считает correction-записи ОБЩЕГО журнала кейса — в них падают done+verify-after позитивного контроля (до-существующий артефакт формы, не регрессия); вердикт негатива несёт STANDALONE форма (ряд 19:07:31 зелёный при коде 10-07)

- [Phase 10]: Plan 10-08: машина отложенного флипа defer-until-confirmed — SetGlobalEngine только после подтверждения доставки (подтверждающий push / клавиша / flipConfirmGrace 300 мс / mismatch / тихий таймаут); release переиспользует flipTo целиком (D-36 не дублируется); ни один release-сайт не сидит на FocusOut
- [Phase 10]: Plan 10-08: owner-approved Rule 4 амендмент — nil-cache word-раунд с ответом-без-набранного-пробега = терминальный контекст (класс учится, раунд исполняет терминальную ветку); fail-closed для кэш-свидетельств сохранён; дрейф 0x9→0x29 документирован датированными рядами
- [Phase 10]: Установка gap-сборки закрытия G-10-1 (v1.1.1-124-g7ace3fd, HEAD 7ace3fd: фиксы 10-07+10-08) на хост существующим процессом 10-06 — НОВЫЙ release-dir, путь отката v1.1.1 нетронут; фикс. путь goswitchctl для всех машинных проверок (не на PATH — новейший releases по mtime) — Вердикт re-acceptance владельца — единственный оракул закрытия G-10-1: машинные предпроверки не заменяют приёмку; вердикт не синтезируется (честный ОЖИДАНИЕ в Closure validation, human_judgment: true в SUMMARY), маршрутизация через UAT end-of-phase; при rejected — СТОП без правок кода, откат по запросу
- [Phase 10]: Answer-only сигнатура клиента — терминальный контекст на обеих ветках вердикта (план 10-10) — Правило владельца 2026-10-13 («обещает окружение, но отвечает протухшим кэшем = всё равно терминал») переносится с содержимого ответа на канал ответа: предикат pendingStaleCache (nil-cache && !acBoundary && !selection) применён на match-ветке HandleSurroundingText байт-той же формой, что и на mismatch-ветке 10-08 — хост-ряды 09:39 (уровень-1 за 1,9-2,4 мс, инверсия delete/commit) шли именно через match-ответ answer-only клиента; класс учится существующим setVerifyDead — шов classifyTerminal един, вето D-55 следует автоматически; fail-closed для кэш-свидетельств сохранён; попутно закрыты WR-02 (epoch-тег VerifyExpiry) и WR-01 (level2Busy) в зоне, которую маршрут делает горячей; реплей журнальных рядов красный-до/зелёный-после (урок 2026-10-12)
- [Phase 10]: Уровень-1 стал двухфазным (план 10-11): коммит отделён от удаления доказательством применения — push/Require-ответ, чей текст-до-курсора не оканчивается на token+tail; фолбэк level1ConfirmBudget 60 мс деградирует к сегодняшней паре с INFO-слагом; flush — единственная точка завершения через захваченный при арме снапшот эмиттера (шесть сайтов); флип уровня-1 — машина 10-08 (deferCorrectionFlip во flush, ноль новых release-сайтов); WR-03 закрыт same-context флап-дисциплиной (снапшот эмиттера FocusOut→FocusIn, интерфейс EventHandler не менялся) — Ряды владельца 09:39 (REJECTED) показали класс A2 на уровне-1: клиентская обработка тесной пары delete+commit переставляется, вставка видна, запаздывающее удаление стирает свежее слово — в обоих терминалах. Спонтанно-пушащий клиент принципиально неотличим от gedit живыми сигналами (маршрут 10-10 его не достигает), поэтому единственный честный фикс — сам рубеж доставки. Фолбэк к сегодняшней семантике гарантирует: завышение бюджета не делает поведение хуже статус-кво. Flush на захваченном снапшоте превращает механику вектора E3 в предохранитель (протухший объект клиент отбрасывает). Флип — реиспользование одобренной владельцем машины 10-08: правило «режим следует за скриптом результата» отложено, не отменено. WR-03 решён сравнением снапшотов (вариант без изменения интерфейса EventHandler): реальные 1–3 мс флап-пары same-engine переживают, реальный переключ окна внутри 10 мс стирает класс — пин 10-07 зелёный без правок.
- [Phase 10]: Реплей-гейт реальных рядов 09:39 исполнен ДО стенда и установки round-2: ReplayHost0939*/TwoPhaseLevel1* зелёные на HEAD, четыре стенд-кейса байт-точные зелёные, gap-сборка v1.1.1-142-g2fbfee1 установлена (откат v1.1.1 назван до приёмки), вердикт владельца — честное ОЖИДАНИЕ — Урок 2026-10-12 (стенд-зелень без реплея = два раунда ложной уверенности) и REJECTED 09:39 обязывают доказывать фикс реплеем реальных журнальных рядов до всякого owner-запуска; владелец — единственный закрывающий оракул G-10-1, его вердикт не синтезируется (T-10-12-01/03)
- [Phase 10]: Роутинг 10-14 по живым рядам отменён: эмиссия DST+Require валит gnome-shell стенда (4/4 signal 11), Require-доказуемая доставка непроверяема как минимум на стенде — Эскалация владельцу (Rule 4): редизайн формы доставки (Require-свободные пробы/раздельная эмиссия/разбор краха) — архитектурное решение; 10-14 без журнального входа не стартует
- [Phase 10]: Гвард DST-эмиссии: DeleteSurroundingText только при перегенерационном свидетельстве материализованности (surrSeen+surrEng — bind к эмиттеру поколения, форма flapEng; clear в FocusOut/Reset-ветке), иначе диверсия в executeLevel2-форму + INFO dst-guarded + corr_dst_guarded в status — план 10-16, T-10-16-01/02 закрыты на уровне машины — Бисекция 2026-10-16 (R2/R6b/R7): DST с любыми параметрами к непроэнерженному контексту в девственном окне валит gnome-shell (mutter 46.2, strlen по NULL, meta-wayland-text-input.c:254); гарантии «окно тёплое» корректор дать не может — свидетельство стало машинным. Bind к эмиттеру (Rule 2 сверх плана) закрывает churn-реминт без жизненной пары (AttachEngine — чистый store); апстрим-фикс проверен GitLab REST API и НЕ СУЩЕСТВУЕТ (strlen по NULL жив до 51.1 + main; частичное харденение 48.0 — 2c42a284/fb86d5d5) — ретест-гейт закрыт на всех существующих версиях, DST-для-терминалов депрекирован, probe-вербы exempt под тем же гейтом
- [Phase 10]: Машина round-4 (план 10-17): drain-settle 150 мс перед коммитом терминальной ветки (мьютекс освобождён на окно — WR-01 накрывает, константа с журнальным происхождением 19:21:26/E3, НЕ конфиг; -debug env-оверрайд fail-closed), флип вне окна (терминальный слот без grace и verify-релизов — только следующая клавиша/подтверждающий пуш; правило 2026-09-28 отложено-не-отменено, валидация владельцем 10-18), delivery-метки INFO без содержимого, abort/commit-дисциплина: свободный стоп только до первого форварда, после — коммит на захваченном снапшоте за меткой context-changed-midflow
- [Phase 10]: Round-4 re-acceptance: установка v1.1.1-180-gefac750 по дословному ритуалу (реплей-ряд 21:32 UTC → стенд re-pin ×4 + drain-ряд 21:39-21:48 → установка 00:51 MSK в новый release-dir); оракул term-word-vte-flip переведён на round-4 release-семантику (keystroke-причина, Rule 3) — Урок 2026-10-12/09:39 обязывает доказывать фикс реплеем ДО всякого запуска; машина round-4 (10-17) не имеет grace/verify-релизов терминального флипа — замороженный оракул кейса 10-08 ждал старый релиз и не мог пройти зелёным на правильной машине; суженная семантика флипа и честный стек доказательств (машинного чтения поля хоста нет) предъявлены владельцу явно; вердикт не синтезируется — UAT end-of-phase
- [Phase 10]: G-10-1 закрыт 2026-10-20 вердиктом владельца «осталось» (UAT Тест 6, selftype): корень — press-only форварды взводили клиентский автоповтор wezterm (исходники e2a98e1b), фикс — пары press+release (амендмент (7) ADR-008, сборка v1.1.1-226-g8bd4edc). Шесть раундов: флап-стойкость → маршрутизация → доставка → гвард mutter → парные форварды. — G-10-1 закрыт 2026-10-20 вердиктом владельца «осталось» (UAT Тест 6, selftype): корень — press-only форварды взводили клиентский автоповтор wezterm (исходники e2a98e1b), фикс — пары press+release (амендмент (7) ADR-008, сборка v1.1.1-226-g8bd4edc). Шесть раундов: флап-стойкость → маршрутизация → доставка → гвард mutter → парные форварды.
- [Phase 9]: [Phase 09 close-out]: 09-02 HALTED честной записью (status: halted) — ядро стоит (десинк engine→stale-context XIM воспроизведён дважды, журналы сохранены), рецепт нативного Wayland доставлен (wezterm-nightly 20261010 + enable_wayland=true, 7365a93 — daily-driver владельца), харнесс headless-green; R2–R6 и two-round RED не исполнены (владелец вышел из роли тестера 2026-10-12); capability-таблица фактически заполнена стенд-рядами Фазы 10
- [Phase 9]: [Phase 09 close-out]: 09-03/09-04 retired superseded (#2349-форма, как 10-14/10-15) — 09-03 доставлен Фазой 10 (ADR-008 Accepted 2026-10-12 планом 10-06, фикс = nightly-рецепт 09-02, зачёт G-10-1 «осталось» 2026-10-20); 09-04 вердикты рассеяны (Telegram AppArmor 2026-10-08 живой пробой — гейт Фазы 13 за владельцем; фаза-7 UAT a11y; фаза-10 ac_role_errors), журнал d09 не создавался
- [Phase 11]: Pre-write валидация writer-метода одноисточна: decodeValid извлечён в load.go — Load и append-гейт (11-03) делят одну строгую семантику KnownFields+Validate, дублированного декодера нет
- [Phase 11]: Потолок 64 appends-пути стоит ПОСЛЕ дедупа и ДО append: sentinel errAutocorrectBlocklistOverCeil называет ТЕКУЩИЙ размер списка; MaxAutocorrectBlocklist экспортирован — единый источник для validate/writer/actor(11-02)/menu(11-04)
- [Phase 11]: Форма-отказ apps_blocklist (не последовательность) реализован на writer-уровне уже в Задаче 1 (errWriterBlocklistNotSequence) — append ребёнка в скаляр портит документ; тест Задачи 2 пинит готовое поведение
- [Phase 11]: Freshness = actor-snapshot, не меню и не кэш: blApp/blFresh под a.mu; пустая/несвежая identity никогда не доходит до меню и композиции (аксессор отдаёт пустое имя при !known — двойной барьер против D-03-мусора); сброс ТОЛЬКО на реальном FocusOut, synthetic-флип G-2-3 и Reset не трогают
- [Phase 11]: EnsureAppid — обёртка над startAppidOnce, а НЕ над ensureAppid: буквально-«обёртка» оставила бы ленивое условие в силе (Pitfall 2 — пункт мёртв при D-54-дефолте); обход условия при сохранении once-per-actor пойман GREEN-прогоном и записан отклонением Rule 1
- [Phase 11]: [Phase 11] Гвард-матрица 11-04 — пин-корпус на готовой композиции: трассер по дизайну плана построил гварды production-качества в GREEN Task 1, матрица закрепляет 8 behavior-строк; план-RED-гейт закрыт трассером (RED_EVIDENCE_OK)
- [Phase 11]: [Phase 11] Потолок blocklist сведён на единый источник: session-константа autocorrectBlocklistCeil удалена, blocklistStateLocked читает config.MaxAutocorrectBlocklist; поведение full байт-то же, корпус 11-02 без правок
- [Phase 11]: [Phase 11] OnConn-проводка blocklist-пункта: Callbacks.BlockCurrentApp + installMenuState (одна точка первой покраски меню: install-пуши 07-06 + начальное состояние пункта до SetMenuSync) + EnsureAppid; живая сборка OnConn — за e2e 11-05 на ВМ (директива 6: проверки продукта только на ВМ)
- [Phase 13]: A11Y-02 закрыт вердиктом владельца «Задокументировать» (2026-11-03, вариант 2 дословно): автокоррекция Telegram недостижима ни в одной форме — переключение работает во всех сборках ×2, стаб идентичен unconfined (потолок Qt6-моста билда, не confinement); D-04 опровергнут; A5 подтверждена; демон не меняется (граница 2026-10-08 в силе)
- [Phase 13]: A11Y-01 зачтён по живому дереву: RED→GREEN пара ×2 (exit 0 + роль 79); слой 3 — честный красный: мост Electron не эмитит identity-события (13-02)
- [Phase 13]: cmdline-доказательство флага на Electron 44 невозможно (argv/environ перезаписываются): замена — pid-множества + экранный дифференциал дерева + ground-truth запуск (13-02)
- [Phase 13]: Рецепт ZCode для 13-03 обязан нести: rsync → chmod 4755 chrome-sandbox → override; caveats: self-rewrite override приложением, флаги только при старте (13-02)
- [Phase 13]: A11Y-03 закрыт доками по рядам пробы: Telegram-рецепт = граница по вердикту владельца «Задокументировать» (без команд установки flatpak — D-04 опровергнут), ZCode-рецепт = проверенная форма (роль 79, три факта установки, честная граница моста); selfcheck в доках — только полный путь /usr/bin/python3 scripts/a11y-selfcheck.py
- [Phase 13]: Residual-risk D-07 задокументирован в обоих README: ручная коррекция на скрытых полях копирует в PRIMARY-выделение; плашка диктора Telegram — ровно в наблюдённой форме (flatpak/tarball, не snap)
- [Phase 12]: Фаза 12 закрыта вердиктом владельца 2026-11-03 (дословно: «коррекция всей строки в wezterm у меня работает, а коррекция выделения мне не нужна»): цель строки достигнута существующей машиной слова Фазы 10 на длинных пробегах — журнал хоста green106 (юнит v1.2.0-alpha.2-83-gda4ced8, 2026-10-31…2026-11-03): 160 коррекций done / 0 skipped / 0 rejected, одиночные жесты до 47 символов (forwards:94 = 47 пар BackSpace+release + commit, машина round-4); примитив чтения выделения (CopyMode→PRIMARY, кандидат capability-таблицы Фазы 9) на живой сел-пробе 12-01 мёртв на корне — все три ячейки RED (физика-wayland / физика-xim / форвард; сентинел-раундтрип доказал: инструмент чтения функционален, красное — свойство рецепта), владельцем не запрошен — рецепт помечен неактуальным для этого применения; фолбэк «буфер вместо выделения» не предлагался и не исполнялся (D-01); 12-02…12-05 retired superseded; кейс term-line-probe остаётся измерительным инструментом (NOT in ci)

### Pending Todos

- None. (Прежний единственный хвост — Orca Round 2 — закрыт: PR #27 слит, by-ear приёмка владельца прошла 2026-10-31; запись удалена 2026-11-06 при послётахной приборке.)

### Blockers/Concerns

- [Phase 13]: planning blocked on Telegram owner decision (лестница: snap → deb/flatpak с разовой проверкой a11y-reachability → демон-fallback)
- [Phase 12] RESOLVED (owner verdict 2026-11-03): feasibility-гейт закрыт — сел-проба 12-01 доказала канал CopyMode→PRIMARY мёртвым на корне (все три ячейки RED, adr-008); владелец снял фазу без провала вехи: цель строки уже достигнута машиной слова Фазы 10 (160 done / 0 rejected / до 47 символов жестом); 12-02+ retired superseded
- [Phase 10 / 10-08] RESOLVED (owner approved semantic amendment 2026-10-13): контрольная точка Task 2 — дрейф подписи клиента wezterm-nightly (0x9→0x29 + Require-ответы протухшим кэшем) закрыт амендментом маршрутизации (pendingStaleCache: nil-cache раунд + ответ-без-набранного-пробега = терминальный контекст, класс учится, раунд исполняет терминальную ветку); fail-closed для кэш-свидетельств сохранён; все четыре живых кейса зелёные на одной свежей сессии
- [Phase 10]: пер-терминальная семантика клавиш (VTE пропускает Shift+Home в шелл, wezterm #4615 может терять Shift) — истина только в живой capability-таблице Фазы 9, не в веб-источниках
- [Phase 9 / 09-02] Live-session gate STILL BLOCKED after four probes: relogin 10:13 applied the formal fresh-session cure; probes 1 (10:39, age 25 min = within D-48 gate), 2 (10:48), 3 (11:01, idle desk, confound removed) and 4 (13:21, prime suspect REMOVED — owner closed all 7 bitwarden processes with explicit approval; bitwarden was autostarting headless `--ozone-platform=x11` every session, which explains why the relogin did not cure) all reproduce the identical ground truth: AT-SPI witness pinned at gnome-shell:WINDOW:chars=-1 through 30× grabFocus pokes, focused-inputs=(), zenity dialog immune to ydotool Enter, stdout empty. Probe 4 microdelta: focus_out/focus_in pairs DID fire at zenity spawn (13:21:08, absent in probes 2–3) — removing bitwarden changed the map dynamics, but focus still does not stick (no stable zenity:TEXT frame, Enter undelivered). Focus machinery alive (owner typing through the daemon 10:14:20/10:33:02). NEXT RUNG IS OWNER-SIDE (executor forbidden): disable bitwarden autostart, relogin with it NOT running, then one witness probe. All four spike cases + TERM-04 regression still need working injection surfaces; running them now would write false verdicts into adr-008-spike-log.md and risk typing into owner windows (T-09-02-03). Committed RED (c21e043) + GREEN (bbd463d) verified (unit corpus, mise run ci green, keys verbatim vs ibuskeysyms.h, go.mod untouched); drafted fixture/case files stay uncommitted in-tree pending the live smoke run.
- [Phase 9 / 09-02] LIVE BISECT VERDICTS (orchestrator, 2026-10-09 ~20:00, all live/no reboot, state restored after each): (1) daemon out of input loop (goswitchd stop + `ibus engine xkb:us::eng`) → probe FAIL — daemon cleared; (2) ALL 6 GNOME extensions disabled → probe FAIL — extensions cleared; (3) client path cleared (GDK_BACKEND=x11 zenity via XWayland FAILS same as native Wayland); (4) /dev/input per-device capture blocked by uaccess for this shell — phantom-event capture not possible non-root. Probe harness rebuilt inline (zenity entry + Atspi StateType walk + ydotool key 28) — reproduces the defect (rc=124, AT-SPI witness pinned gnome-shell|FOCUSED). Conclusion: map-time focus-grant is yanked at compositor level; with userspace exonerated live, kernel 7.2.9-2 (T2, updated Oct 8 00:24) remains the only delta — fix requires reboot/kernel update (owner declines). ADAPTATION DECISION (owner-authorized 2026-10-09 «справиться без шаманства»): 09-02 proceeds in MANUAL-ACTIVATION mode — machine maps fixture windows, OWNER CLICKS the window (the production gesture anyway: users focus terminals by clicking), machine waits for a stable-focus marker (daemon focus_in / AT-SPI ACTIVE on the fixture), then injects/observes. Every verdict line in adr-008-spike-log.md gets `activation: manual-click` so the evidence stays honest; caps-table rows record per-terminal whether the yank affects them at all (all probes so far were zenity — terminals are genuinely untested). If even owner-clicked surfaces reject injected keys → deeper defect, STOP with evidence (that would threaten the phase, not just its convenience).
- [Phase 9 / 09-02] Manual-activation harness is LIVE and honest (19:52-19:56 run): spike-smoke built its manual gates into the drafted cases (waitManualClick: AT-SPI witness OR fresh daemon focus_in pair above post-settle base; await logged every 15 s; activation: manual-click marker auto-prepended to every journal row; per-run map-time auto-grant observation row), fixture window mapped and the case waited the FULL 3-minute budget — NO CLICK ARRIVED (owner apparently away), so the case FAILED at the gate exactly as designed: no injection into the unfocused surface, journal abort row written, unit daemon restored to active. The harness itself needs no further work; live runs need the OWNER PRESENT and clicking each mapped window (zenity removed from the spike flow — the click replaces it).
- [Phase 9 / 09-02] MANUAL ACTIVATION EXHAUSTED (clean run 21:37–21:41, orchestrator hands-off per hygiene notice; owner present and confirmed «clicked every window, including the wezterm fixtures»): the fixture mapped and its pane program RAN (readiness marker — the A3 PROG fix: `--config-file` is a TOP-LEVEL flag, after `start` the CLI rejects it outright, pinned 21:22 after two aborts where NO window ever existed), yet ZERO IM contexts of ANY kind engaged the stand daemon during the full 3-minute click window (0 caps records — run 3, contaminated 21:26–21:35, had shown 4 foreign 0x29-class mints incl. engine/4 goswitch-ru; the clean run shows even re-mints require the owner clicking their OWN already-running apps). Sequence of gate strengthenings pinned two false-pass classes first (bare focus pairs 21:17; foreign context mints 21:22 — incl. one stray probe-forward 'x' likely landed in the owner's terminal, noted honestly): the final caps-0x9 client-fingerprint gate is sound. CONCLUSION: the compositor focus-yank defeats CLICK-granted focus for NEW surfaces — the defect is deeper than activation; no injection evidence is producible on this session, honestly (stop-condition a). The spike program (tasks 1–3 live parts) stays halted; REMAINING RUNG (owner-side): reboot into kernel 7.2.9-1 (boot-0 correlation; the Oct 8 7.2.9-2-t2 update is the only uncleared delta) and re-run the whole program on a working session — or abort/defer the phase. Harness commits pending the live green; RED (c21e043) + GREEN (bbd463d) stand.
- [Phase 9 / 09-02] BATCH2 HALTED BY OWNER (2026-10-11 ~19:10, писк/окна): R1 spike-smoke записал FAIL «arming gate: no key-trace record after 5 modifier taps» ПРИ подтверждённом клике (focus-пары демона 18:57:50) и видимой инъекции в окне — противоречие зафиксировано дословно в adr-008-spike-log.md, разбор за следующим заходом. R2–R6 не исполнены. Центральное свидетельство среды подтверждено валидацией: фоновые окна мертвы для клавиатуры (auto-grant нестабилен / AT-SPI ✗ / EWMH ✗ / клик ✗), окна владельца живы; AT-SPI-репортинг фокуса недостоверен глобально — свидетеля убрать из маркеров стенда. Runbook «владелец запускает → кликает → инъекция видна» доставлен; остался нерешённым арминг/трейс на стороне кейса. Все процессы пакета убиты, агент остановлен; живая часть 09-02 ждёт нового захода (сначала починить arming-gate, без звуковых циклов).
- [Phase 9 / 09-02] OWNER ENDED LIVE-TEST PARTICIPATION (2026-10-12 ~02:00): after a day of harness failures the owner refused the tester role outright. Live rounds R2–R6 remain unexecuted and stay blocked on the environment: background-spawned windows are keyboard-dead on kernel 7.2.9-2-t2 (attribution defect, proven), and machine focus-detection proved unfixable at acceptable cost (six harness patches, all superseded). WHAT STANDS COMMITTED: the phase's core scientific result — engine→stale-context desync (XIM) reproduced twice, dated verdict rows + preserved daemon journals (a7ac579, 4953d78, 5a5b9f3, evidence-20261011-*.log); harness rewritten headless-green through 47e0583 (one observation layer, silent, patient daemon lifecycle, pty-armed gates, replay-pinned classifiers). PATHS FORWARD (owner's call, urgent): t2-linux kernel fix lands → re-run the 5-case runbook as-is; or a CI-runner desktop with working focus → run headless-owned; or resume owner-run commands if ever desired. The spike log's desync rows are already usable by phases 10/12 as feasibility evidence per the plan's own semantics.
- Ячейка silence-matrix role-60 мигрирована на арминг-ожидание terminal-veto (D-55 переносит вердикт из confirm в арминг) — записана в WINDOWS.md как deviation, открытой до фазовой верификации
- [Phase 10 / 10-08] CHECKPOINT (blocking-human, 2026-10-13): Задача 1 (машина отложенного флипа defer-until-confirmed) закоммичена (5a47555 RED, bfdeaf1 GREEN, mise ci зелёный). Задача 2 (стенд: re-pin замороженных рядов + term-word-vte-flip + амендмент ADR-008) заблокирована дрейфом стенда: wezterm-nightly клиент на ВМ минтит caps 0x29 (surrounding-бит анонсируется) против запиненного 0x9 и отвечает на RequireSurroundingText протухшим кэшем; подпись стабильна через ibus-restart и reboot ВМ, пакеты старше зелёных рядов 10-06. Починка в демоне = смена семантик 10-04/ADR-004 (Rule 4). Ждёт вердикт владельца: (1) семантическая дельта плана, (2) ручная активация стенда кликами, (3) поиск источника дрейфа 0x9→0x29, (4) закрыть план с задокументированным окруженческим хвостом. Возобновление: SendMessage агенту agent_5a61967f-ffab-4383-afff-962bf2450d7b с выбранным вариантом. 10-09 (хост-ревалидация) стоит за 10-08.
- [Phase 10 / G-10-1] Re-acceptance 2026-10-14 09:39 MSK — REJECTED владельцем: в обоих терминалах «вижу привет, и он удаляется». Журнально: оба жеста прошли уровнем-1 (done за 1,9–2,4 мс, мгновенный флип +0,03 мс) — терминальная ветка и оба фикса не получили управления, классификация терминала на хосте не включается (a11y-identity недоступна ac_role_errors=47, verifyDead не выучен к жесту); «появляется и удаляется» = инверсия delete-surrounding/commit на уровне-1. Нужен новый gap-цикл: /gsd-plan-phase 10 --gaps — фикс обязан реплеем журнальных рядов 09:39 доказываться ДО запуска владельцем (урок 2026-10-12). Откат на v1.1.1 по запросу владельца (не запрашивался). Ряды: DEBUG-term-host-live-failures.md Closure validation 2026-10-14 09:39; UAT Тест 3 rejected.
- [Phase 10 / G-10-1] Re-acceptance round-2 (2026-10-14 19:21 MSK) — REJECTED: «поведение в wezterm НЕ изменилось». Журнал: терминальная ветка ВОШЛА в работу на хосте (done +144 мс vs 2 мс вчера; флип отложен +104 мс; terminal-veto +2 с — класс выучен впервые), т.е. фиксы round-2 работают как задумано; потеря сместилась на доставку пакета level-2 (перестановка вставка/BackSpace-форварды под хостовой задержкой wezterm; класс A2 внутри level-2; стенд невоспроизводим; verify-после слеп — answer-only клиент не пушит). Нужен цикл №3: доказуемая доставка чанков терминальной записи (двухфазность по Require-ответам клиента ИЛИ delete_surrounding_text вместо форвард-бекспейсов — поддержку проверить на стенде). Ряды: DEBUG Closure validation 19:21; UAT Тест 4 rejected. Откат владельцем не запрошен.

### Quick Tasks Completed

| # | Description | Date | Commit | Directory |
|---|-------------|------|--------|-----------|
| 261108-o4k | README: мотивационная вводная часть + ироничное сопроводительное письмо (docs/PROMO.md) | 2026-11-08 | 41eae66 | [261108-o4k-readme-motivatsionnaya-vvodnaya-chast-ir](./quick/261108-o4k-readme-motivatsionnaya-vvodnaya-chast-ir/) |
| 261108-qwa | Релизы: linux/arm64 в оба билда goreleaser (A7 исполнен, запрос владельца 2026-11-08) + обе архитектуры в README RU/EN | 2026-11-08 | b485d2f | [261108-qwa-relizy-dobavit-linux-arm64-k-reliznym-bi](./quick/261108-qwa-relizy-dobavit-linux-arm64-k-reliznym-bi/) |
| 261109-iqr | README RU/EN: раздел «Альтернативы» (6 проектов по исходникам) + docs/IDEAS.md — реестр 32 идей для заимствования | 2026-11-09 | 9a8a3c2 | [261109-iqr-alternatives-readme-ideas-registry](./quick/261109-iqr-alternatives-readme-ideas-registry/) |
| 261111-i9r | README RU/EN: «Протестировано»/«Где предположительно заработает» — Ubuntu 24.04/GNOME 46 + критерий GNOME-on-Wayland-с-IBus, границы arm64/GNOME>46/без-IBus/X11 | 2026-11-11 | cc61ecc | [261111-distro-info-readme](./quick/261111-distro-info-readme/) |
| 261212-ido | Хоткей report_combo (дефолт ctrl+alt_r): запись последней конвертации было/стало в JSONL-лог ~/.local/state/goswitch/conversions.log для анализа и исправления таблиц | 2026-12-12 | 24f4f29 | [261212-ido-add-a-report-wrong-conversion-hotkey-a-c](./quick/261212-ido-add-a-report-wrong-conversion-hotkey-a-c/) |

## Deferred Items

Items acknowledged and deferred at milestone close, most recent first:

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| deferred_items | 02: персистентный AT-SPI wedge после серий SIGKILL (bus-restart remedy; кандидат CI-runner book) | acknowledged | 2026-10-08 | v1.0.0 |
| deferred_items | 02: verify-after на stale первом пуше (grace-window кандидат) | acknowledged | 2026-10-08 | v1.0.0 |
| deferred_items | 02: ydotool "Escape" резолвится в физическую E (однословный фикс "esc") | acknowledged | 2026-10-08 | v1.0.0 |
| deferred_items | 04: combo-word-layout флак после reload при необычном фокусе (surface-hold кандидат) | acknowledged | 2026-10-08 | v1.0.0 |
| deferred_items | 05: префлайт injection-selftest тап = реальный флип на установленном столе | acknowledged | 2026-10-08 | v1.0.0 |
| deferred_items | 06: session drift первых клавиш после флипа (WINDOWS #13, средовой; ночной D-48 — машинный гейт) | acknowledged | 2026-10-08 | v1.0.0 |
| deferred_items | 07/08: флаки ctlsvc/config/appid под -race нагрузкой (bus-isolation hardening кандидат) | acknowledged | 2026-10-08 | v1.0.0 |

## Session Continuity

Last session: 2026-12-12T00:00:00Z
Stopped at: Quick task 261212-ido завершён — хоткей report_combo (дефолт ctrl+alt_r, пусто = выключено): последняя попытка конвертации было/стало пишется в JSONL ~/.local/state/goswitch/conversions.log (D-20 не ослаблена — journald текст-свободен); PR #35 слит 2026-12-12 после gosec-фикса (golangci-lint 2.16.0 поднял G301/G306 на старых файлах — точный пин линтера в mise.toml, прецедент D-38); релиз v1.2.4 опубликован 2026-12-12 11:09 UTC (Latest, оба архива + checksums) и установлен локально (бинарники в ~/.local/bin, daemon version=1.2.4, config_valid=true); живая проверка хоткея — на ВМ goswitch-stand (директива 6); next: /gsd-new-milestone (вход — P1-идеи docs/IDEAS.md)
Resume file: None

## Operator Next Steps

- Start the next milestone with /gsd-new-milestone
