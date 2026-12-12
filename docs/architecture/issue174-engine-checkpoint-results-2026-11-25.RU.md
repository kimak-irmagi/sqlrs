# #174: интегрированная контрольная точка engine, 2026-11-25

Статус: обе полные default-engine команды прошли на одном v7 snapshot из
763 файлов. Независимые native Liquibase (5), native DBMS (1) и targeted race
(224) проверки тоже прошли без пропусков и ошибок. Эта точка не завершает
конечную программу или #174; профили покрытия не объединяются.

## Воспроизводимые исходники

`coverage/programme-2026-11-25-continuation-v7-build-sources.json`, SHA-256
`f24268703f32e77d1baef921e2218764b5dc6d1635a1f326d1574c70e655a57c`,
содержит 763 Go/module файла. Каталог `-build-inputs/` сохраняет точные bytes и
сопутствующие входы. v7 provenance доказывает добавление семи тестовых файлов
относительно v6 без изменения или удаления прежних Go/module исходников.
Добавления проверяют selected failure, canonical planning projection и metadata,
snapshot authority, потерю credential, retained cancellation и helper IO через
существующие утверждённые зависимости.

Каждая полная команда использует `go test ./... -p=1 -count=1 -timeout=30m
-coverpkg ./...`, собственный профиль и строгую проверку source до/после.
Префиксы: `backend/local-engine-go/coverage/issue174-programme-2026-11-25-` плюс
`windows-engine-continuation-v7` либо `linux-engine-continuation-v7`. Сохраняются
command/toolchain/environment, JSON events, stderr, exit, profile, построчный
summary и verification receipt. Подсчёт включает parent/subtest events.

| Полная команда | Pass | Skip | Fail | Покрыто / всего | Покрытие | Ещё statements для 95% |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Windows | 9230 | 57 | 0 | 16466 / 17567 | 93,7326% | 223 |
| Linux | 9253 | 53 | 0 | 16612 / 17718 | 93,7578% | 221 |

| Пакет ниже минимума | Windows | Linux | Ещё statements, Windows / Linux |
| --- | ---: | ---: | ---: |
| prepare | 5443 / 5847 (93,0905%) | 5423 / 5833 (92,9710%) | 112 / 119 |
| prepare/queue | 3744 / 4167 (89,8488%) | 3745 / 4167 (89,8728%) | 215 / 214 |
| cmd/sqlrs-engine | 374 / 394 (94,9239%) | 374 / 394 (94,9239%) | 1 / 1 |
| snapshot | Не менее 95% | 268 / 285 (94,0351%) | 0 / 3 |

Остаток рассчитан как `ceil(total * .95) - covered`. Общий процент модуля не
заменяет утверждённый минимум затронутого пакета. Остальные группы пакетов этих
профилей достигли 95%. Пропуски явно учтены; native opt-in не может пройти
квалификацию с пропусками.

## Независимые проверки и следующие тесты

Native Liquibase (пять roots), native PostgreSQL DBMS (один root) и выбранные
SQLite race controls отдельно прошли на этом frozen snapshot. Точные
счётчики и hashes исходных событий сохранены в
`coverage/issue174-required-controls-2026-11-25-v7.json`.
[Карта native-наблюдений](issue174-native-observation-map-2026-11-25.RU.md)
показывает реализованные NW05/NW06 assertions; preflight образов или default
подстановка их не закрывают. Required-native wrapper сохраняет точные image/JDBC
входы до/после, ожидаемые roots и отсутствие skipped/failed tests.

Четыре следующих тестовых файла остаются вне frozen Go source во время этих
команд. Общий Windows overlay `current-readers-prune-overlay-v1` прошёл
293 события; тот же общий Linux overlay также прошёл 293 события. Они проверяют current
lifecycle pool/COMMIT, обязательные входы, целостность planning-чтения и
transaction/settlement удаления capture предыдущего шага. Настоящие SQL effects
передаются SQLite; verifier doubles доказывают только metadata. Старые тесты и
продуктовый код не менялись. Выбранные профили не прибавляются к полным процентам.
Интеграция требует точного совпадения bytes неизменяемых входов и отдельной
записи эквивалентности source.

## Открытые границы программы

Построчные отчёты сохраняют крупнейшие остатки: planning recovery readers,
projection ownership, manager/execution, disposal и finalization. Требования
без нынешних producers отделены от достижимого normal-path поведения.
RF-разрешение constructed consumers не разрешает новый recovery producer,
replay dispatcher или выдуманную физическую absence. Положительные RF истории
transferred/released и законно closed nonstart остаются открытыми prerequisites.

[Предложение IO собственных артефактов](issue174-owned-artifact-io-proposal-2026-11-25.RU.md)
и [аудит неиспользуемого reconciler](issue174-capture-reconciler-audit-2026-11-25.RU.md)
остаются предложениями: не согласованы и не реализованы. Прежнее FileOps
разрешение ограничено тремя названными провайдерами. Живые sentinel/interfaces
недоступного capture не предлагаются к удалению. Остатки cmd/snapshot подчиняются
тем же правилам требований, согласования и native evidence: невозможный путь
файловой системы или выдуманный native успех не закрывают эти пакеты.

[Полный CLI refresh](issue174-cli-refresh-results-2026-11-25.RU.md) сохраняет
четыре CN05.1 leaf failures, зависимых от #173; оба утверждённых требования
search-path сохранены. Зелёная CLI-приёмка, завершение roadmap, ready PR и итоговое
достижение 95% в этой точке не заявляются.
