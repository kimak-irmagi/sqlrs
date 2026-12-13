# #174: разбиение PR для ревью

Статус: предложение границ ревью; ветки, commits, PR и scope не менялись.
П. 4 корневого AGENTS.md требует предложить разбиение слишком большого изменения.
В текущем дереве 154 новых Go-файла / 27851 строка, 100 новых Markdown-документов
и 34 изменённых tracked files (+702/-375 на момент проверки). Большая часть
нового Go — тесты: CLI 2072 строки, sqliteconn 2590, queue 11416, prepare 9843,
прочие пакеты engine 1930. Это размеры всего рабочего дерева, а не credit
реализации или покрытия отдельного PR.

Сохранить одну утверждённую программу и требования, выделив шесть частей ревью:

| Часть | Конкретная граница | Зависимость и предмет ревью |
| --- | --- | --- |
| 1. SQLite panic и владение транзакцией | `internal/sqliteconn`, store integration, queue `finalization_connection.go`, связанные тесты и утверждённые ADR/design panic boundary | Optional driver interfaces, physical lease ownership, сохранение ошибок и отсутствие утечек database/sql locks; настоящие SQLite и race проверки |
| 2. Границы owned IO и native access | Immutable FileOps/providers, service/projection handles, projectionMarkerIO/effectiveconfig factory, ManagedAccess, связанные OA/W тесты и документы | Необходимые transaction prerequisites из части 1; сохранение контрактов directory sync/reopen и native adapter wiring |
| 3. CLI coverage | Разрешённая адаптация фикстур старых тестов и 11 новых Go-файлов CLI: CI/CR/CF/CN с утверждёнными планами | Ревью независимо от engine internals; CN05.1 остаётся зависимым от #173, все проверки сохраняются |
| 4. Queue fixtures и normal histories | Общие real-SQLite fault connectors/seeds, admission/readiness/bindings/normal publication controls | Зависит от части 1; общие test helpers должны предшествовать использованию, guarded histories сохраняются |
| 5. Queue failure и settlement | Selected/published disposal, retirement, lost-COMMIT/readback/failure matrices, metadata continuation из 94 events и RF active-consumer controls | Зависит от 1/4; полный независимый inventory, authority и same-pool reconciliation; RF discharged/closed prerequisites открыты |
| 6. Worker/provider/snapshot coverage и итог интеграции | Остальные prepare/provider/engine тесты, SB01–SB02, точные утверждённые удаления в четырёх файлах, программа/результаты и final evidence index | Зависит от части 2 и нужных helpers; полный стек сохраняет все тесты и acceptance gates |

До применения разбиения нужно уточнить зависимости helpers на уровне файлов
и сохранить собираемость каждой части. Нельзя переносить покрытие полного дерева
на меньшую часть, выводить per-PR процент, ослаблять тесты или снижать общие CI
пороги. Текущие полные Windows/Linux квалификации относятся только к полному
замороженному combined-v15 набору. Реальные части требуют подходящих проверок,
а интегрированный стек — финальной квалификации. Красный промежуточный gate
остаётся красным; предложение не разрешает merge и не вводит новое исключение.

Утверждённые design и ADR компонента должны идти с его реализацией. Исторические
результаты сохраняют привязку к исходному source. Final evidence/index и владение
незавершёнными требованиями остаются в интеграционной части; отдельный меньший
PR не может объявлять #174 завершённой.

Ревью проверило сохранение программы, source/test attribution, порядок helpers,
документацию компонентов, неизменность порогов и CN/RF зависимости. Известных
P0–P2 ошибок на уровне предложения нет. Точное распределение файлов/commits и
проверка его собираемости пока не выполнялись и не заявляются.
