# #174: продолжение покрытия normal lifecycle

Статус: полные Windows/Linux engine и перечисленные focused checks проходят
на одном снимке. CLI refresh выполняется; общее acceptance остаётся открытым.
Это внутренняя точка утверждённой конечной программы, не запрос согласования
новой микроитерации покрытия и не завершение #174.

## Исходники и граница квалификации

Полный Windows engine использует зафиксированный снимок
`coverage/programme-2026-11-25-lifecycle-v2-build-sources.json`, SHA-256
`48557cfcfc6166405952dfacd0f32c49d282c4cd0f6c918b8f024a32125aa1cd`.
В его 743 Go/module-файлах относительно RF добавлено ровно 11 тестовых файлов;
прежние Go/module-файлы не изменены и не удалены. Происхождение подтверждает
`coverage/issue174-programme-2026-11-25-provenance.json`; точные исходники и
supporting inputs сохранены в соответствующем каталоге `-build-inputs/`.

При разработке конфликт имени заменил старую planning launch matrix. Проверка
происхождения отклонила такой набор до квалификации. Старый файл побайтово
восстановлен из RF, новая lifecycle matrix помещена отдельно в
`issue174_planning_launch_lifecycle_matrix_test.go`. Обе проходят вместе
(74 тестовых события). Отклонённый capture v1 не является квалификацией.

Префикс полного Windows запуска —
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-windows-engine-lifecycle-v2`.
Проверяются все engine packages с `-p=1 -count=1 -timeout=30m -coverpkg ./...`.
Команда и проверки исходников до/после прошли: **8417 pass, 0 fail,
57 skip; 16266/17567 = 92,5941%**. Относительно полного RF Windows запуска
добавлено 157 statements при прежнем знаменателе. Для минимума 95% нужно ещё
423 covered statements (требуется 16689). Объединения профилей нет.
Строгий `.summary.json` сохраняет per-file uncovered blocks и координаты строк.
Полный Linux запуск на этом снимке также прошёл: **8449 pass, 0 fail,
53 skip; 16417/17718 = 92,6572%**. Linux нужно ещё 416 statements для минимума
95% (требуется 16833). Ни одна платформа не заменяет native-квалификацию;
профили разных команд и ОС не объединяются.

## Focused observations

Каждое число включает parent/subtest events одной команды. Их нельзя складывать
как уникальные случаи или объединять для вычисления процента покрытия.

| Суффикс development-команды | Pass / fail | Требование |
| --- | ---: | --- |
| windows-development-overlay-v3 (префикс next) | 103 / 0 | Psql publication/capacity/state-read refusal, отмена после retirement INSERT, late finalization/reference/retention |
| lifecycle-matrix-v1 | 178 / 0 | Session transfer, runner, readiness, invocation, publication, stop/restart; реальные read/stream и READONLY refusals |
| planning-matrix-v1 | 260 / 0 | Plan/explanation/retained planning exit, quiescence/retention, capture/result/completion/projection/decision |
| launch-restored-v2 | 74 / 0 | Прежний launch test и normal image/state launch, managed assignment, activation и первые executor boundaries |
| zero-row-matrix-v1 | 29 / 0 | Настоящий SQLite READONLY для достигнутых DML без изменённых строк; полный rollback с sqlite_sequence |
| repeat-matrix-v2 | 250 / 0 | Сохранение committed evidence/canonical results; отказ повторного execution request; retention добавляет одно проверенное observation |
| success-matrix-v2 | 163 / 0 | Working instance publication, projection confirmation и terminal commit; реальные BUSY/lost reply/uncertain readback |
| completed-read-v1 | 90 / 0 | Чтение завершённых plan/projection/decision, read-only resume authority, query/stream refusal без partial proof |
| host-boundary-v2 | 20 / 0 | Явные WSL conversion controls/refusals и нынешняя классификация исходов host planning/execution |
| fresh-overlay-v1 | 45 / 0 | Свежая working DB после публичного удаления последнего cache entry; ровно один оставшийся child и отказы достигнутых startup/step/publication boundaries |
| typed-overlay-v6 | 7 / 0 | Шесть сценариев отказа typed metadata с сохранением полного inventory и порядка native observations |
| cancel-lifecycle-overlay-v3 | 192 / 0 | Cancellation request/disposal/retirement/discard до finalization; настоящие read/stream/READONLY refusals и сохранение foreign owner |
| complete-ports-overlay-v1 | 180 / 0 | Семь connected outcomes через дополнительные существующие journal ports; точный успешный префикс и nonterminal pause без приватных деталей при отказе |

Если не указано иное, суффиксы используют `issue174-programme-2026-11-25-`
в engine coverage. `fresh-overlay-v1` — отдельный development overlay вне
зафиксированной команды из 743 файлов. Точные overlay/draft hashes указаны
в `.command.json`; кандидат до интеграции остаётся вне Go source.
Typed, cancellation-lifecycle и complete-ports overlays также отделены от снимка.
Эти четыре кандидата до интеграции остаются вне Go source и не дают покрытия
зафиксированным полным командам. Широкая development Scan matrix
с 762 passes сокращена до шести недублируемых требований; сотни повторяющихся
тестов в исходники не добавляются. Отказы черновиков не считаются продуктовыми
регрессиями или acceptance coverage.

Positive controls используют normal admission, retained planning и managed
publication writers, настоящие SQLite/files/access owners и независимые peer
inventories. READONLY — настоящий отказ SQLite с включёнными guards схемы,
включая zero-row statements; affected-row count и успешный COMMIT не подделываются.
Metadata verifiers и ManagedAccess observers не доказывают native absence или
password verification. Полные source/owner checks и committed peer outcomes
отделены от неопределённых результатов API.

Fresh workflow завершает cold publication, удаляет published instance и только
конечный state через существующий deletion API, затем запускает следующий
admitted job с двумя сохранёнными префиксами. Полный control требует одного
нового child, disposal несовпадающего preview, трёх успешных logical steps и
одной surviving published DB. Отказы сохраняют достигнутые locators,
не повторяют SQL префикса и оставляют nonterminal pause без приватных деталей.

## Оставшаяся работа

Интегрировать четыре проходящих кандидата продолжения, обновить CLI/native
evidence там, где требуется, и продолжать нынешний построчный аудит требований
по утверждённой программе. Необязательное удаление unused helper
имеет собственные [аудит](issue174-capture-reconciler-audit-2026-11-25.RU.md) и
ожидаемое решение, не задерживая независимые тесты. RF01 discharged histories/
RF02 closed nonstart, native NW05/NW06, CLI CN05.1/#173 и общий минимум 95%
остаются открытыми. Завершение roadmap, готовность PR и объединённое покрытие
из разных команд/профилей/ОС не заявляются.
