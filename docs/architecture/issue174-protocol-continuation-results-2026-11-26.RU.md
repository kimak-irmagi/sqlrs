# #174: результаты продолжения protocol coverage, 2026-11-26

Статус: девять утверждённых тестовых файлов интегрированы и проверены. Общая
приёмка #174 остаётся открытой. В этом продолжении не менялись существующие
тесты и product-файлы; owned-artifact implementation остаётся ранее проверенной
[реализацией v9](issue174-owned-artifact-results-2026-11-26.RU.md).

## Точный исходный код и область проверок

`coverage/programme-2026-11-26-protocol-v12-build-sources.json` содержит 789
Go/module inputs; SHA-256:
`503cf3d9c90f9b09701ec84d049f78973f606efb49f8debee3de5bbc49bb3a7a`.
Все прежние 780 inputs v11, включая существующие тесты, побайтно совпадают.
Девять дополнений скопированы без изменений из совместно собранных overlays;
receipt: `coverage/issue174-protocol-continuation-integration-20261126.json`.

| Утверждённое семейство | Добавленные наблюдения |
| --- | --- |
| T02/J02 | Retirement transferred working instance: каждый достигнутый read, effectful statement и lost-COMMIT settlement read; опубликованные DB/access остаются живыми. Полные settlement-read матрицы для failure, cancellation, plan, explanation и prepare success. |
| J02 | Существующая guarded pending-restore fixture: полный failure-owner read, неверные observations и точный повтор на том же пуле. Новый restore producer не добавлен. |
| W02/O02 | Отказ каждой достигнутой entropy allocation в cold/retained и fresh-working workflows через существующий randReader. После отказа нет новых SQL, DB allocation или instance publication. |
| P02/J02 | Повторы planning artifact передают точные сохранённые refs; normal observer не выдаёт неподдерживаемые stdout/stderr/manifest proofs. |
| J02/T02 | Отмена readiness до/после наблюдения, занятый writer pool, изменённое повторное наблюдение и сохранённый первый timestamp. |
| O03 | Существующие host/container argument forms, Windows path-value validation, сохранение generic option, неверная checksum metadata с полным SQL/hash fallback. CLI search-path admission не менялся. |
| S01/M01 | Реальный initialized-store factory refusal с Podman `<none>` metadata, без SSH key и advertised endpoint, с закрытым owned DB. Command metadata — unit observation, не native container absence. |
| RF01–RF03/J02 | Неверные selection/disposal/link observations отклоняются без изменения настоящей guarded history; точный повтор на том же пуле проходит. Эти отказы не закрывают оставшиеся корректные discharged/closed histories. |

## Независимые завершённые команды

Все команды используют Go 1.25.5 и обычные Go cache locations. Сохранены точные
command/environment/source hashes, raw JSONL, exit, coverage и verification.
Исходники проверены до и после каждой команды. Полные кампании выполнялись
последовательно; failed/focused/default/native/OS profiles не объединяются.

| Область команды | Windows | Linux |
| --- | --- | --- |
| Полные prepare/queue на замороженном v11, до девяти дополнений | 7701 pass, 24 skip, 0 fail | 7480 pass, 22 skip, 0 fail |
| Полный cmd/sqlrs-engine с точным новым M01 overlay | 101 pass, 0 skip/fail | 101 pass, 0 skip/fail |
| Все новые семейства на фактическом интегрированном v12 | 909 pass, 0 skip/fail | 909 pass, 0 skip/fail |

Полное покрытие пакетов v11: Windows prepare — 5515/5882 (93.7606%), queue —
3818/4167 (91.6247%); Linux prepare — 5503/5868 (93.7807%), queue — 3818/4167
(91.6247%). Command package достигает 375/394 (95.1777%) на обеих ОС.
Его compiler inputs эквивалентны v12: новый command test совпадает, восемь
остальных дополнений являются dependency test files и для command package не
компилируются. Хеши и Go-list проверка:
`coverage/issue174-v12-command-source-equivalence-20261126.json`.

Focused v12 profile — только диагностика новых семейств: 4730/10443 Windows,
4722/10429 Linux. Это не full-package/module acceptance rate. Новый full-v12
module rate не заявляется. Последние полные engine-module значения остаются
у checkpoint v9: 94.3444% Windows и 94.4038% Linux на его точных прежних исходниках.

Более узкая полная команда prepare/queue исключает callers из других engine
packages. В сравнении с full v9 в этой области отсутствуют 46 ранее достигнутых
schema statements и несколько других caller-reached statements. Это не новая
регрессия product-кода и не повод дублировать installer tests. Независимая
per-block диагностика обнаружила 70 ранее недостигнутых v9 statements,
исполненных новыми семействами на каждой ОС. Это не merged profile и не прогноз
процента приёмки.

## Сохранённая диагностика и решения

Первая Windows-попытка использовала 12m, хотя прежние измеренные времена пакетов
составляли 1092.933s и 1186.444s. Её точный owned process tree остановлен до
недостаточного deadline. Это незачтённая остановленная попытка. Успешный повтор
использует прежний лимит 30m и `-p=1`, исходный код не менялся.

Неудачные development diagnostics сохранены отдельно: пропущенная скобка/API
assignment в новых незавершённых фикстурах; legacy optional-owner SQLite control,
отклонённый обычным managed admission; неверное черновое ожидание mount родительского
каталога, исправленное по действующему single-file mount контракту; Windows
command fixture, интерпретировавшая `<none>` как shell syntax. Последняя теперь
использует raw Go child. Ни одна проверка не удалена, существующие тесты не
менялись, schema guards не отключались, неудачные попытки не стали qualification.
Неподдерживаемый черновой legacy positive control не интегрирован и не засчитан.

[Кандидат reconciler на 47 statements](issue174-capture-reconciler-audit-2026-11-25.RU.md)
и [семь closed-DTO/parser error-ветвей](issue174-closed-dto-audit-2026-11-26.RU.md)
не применены и требуют собственных явных решений. Candidate overlays проходят
13 и 34 проверки соответственно на обеих ОС; это не approval и не native
qualification. Прежнее S01-разрешение на три удаления не расширяется автоматически.

Открыты: package/module acceptance 95%, корректные RF transferred/released и
законно closed histories, локальная интеграция CN05.1/#173 и свежая итоговая
full/native/race qualification. Прежние v9 native/race результаты отделены.
Завершение roadmap и готовый PR не заявляются.

Machine aggregate: `coverage/issue174-protocol-continuation-controls-20261126-v12.json`.
Подробные per-line/package reports сопровождают команды в
`backend/local-engine-go/coverage/issue174-continuation-2026-11-26-*`,
`issue174-podman-startup-2026-11-26-*` и
`issue174-protocol-continuation-2026-11-26-*`.
Архив доказательств: `coverage/issue174-protocol-evidence-2026-11-26-v12.zip`
с отдельным SHA-256 receipt и member manifest. Старые архивы не перезаписываются.
