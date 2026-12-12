# #174: интегрированные проверки чтения и retirement

Статус: четыре утверждённых J01/J02/P02/T02 тестовых файла интегрированы.
Их точный compiled Go/module input set проверен успешными общими Windows/Linux
overlays. Это выбранная квалификация, а не новый полный процент engine.

Snapshot из 767 файлов:
`coverage/programme-2026-11-25-continuation-v8-build-sources.json`, SHA-256
`c8cb646c97402314655122be12b1315e310b6f52c690c6a83ad5108cd1c04c35`.
Provenance доказывает ровно четыре добавленных теста относительно v7 без
изменения или удаления прежних Go/module файлов. Квитанция интеграции:
`coverage/issue174-programme-2026-11-25-readers-prune-integration.json`.
Её неизменяемые входы точно совпадают с установленными bytes. Source closure
проверяет каждый v7 Go/module hash и все четыре overlay replacement против v8;
различия supporting inputs ограничены документами измерений. Команды проверок
скомпилировали тот же Go/module набор до интеграции, поэтому повторять
тождественные выбранные проверки ради копирования файлов не требуется.

| Файл | Утверждённое требование |
| --- | --- |
| `issue174_lifecycle_pool_commit_test.go` | Нынешние normal session/planning/binding/launch/cancellation writers: реальный closed pool и потерянный ответ настоящего COMMIT, точная durable history без replay. Evidence ID, возвращённый completion/stopped вместе с ошибкой, остаётся информационным locator, а не authority. Новые clock observations сохраняют прежнее evidence и ограниченные timestamps. |
| `issue174_lifecycle_input_refusal_test.go` | Недостающие обязательные владельцы, неверные generation/runtime/time/exit/proof отклоняются без потребления полноценной normal history и без выдачи authority. Нет uninitialized-store фикстур. |
| `issue174_planning_reader_integrity_test.go` | Повреждение реально возвращённых planning/result/projection/decision metadata приводит к отказу с нулевым результатом, неизменным независимым inventory и повторным использованием того же single-connection reader pool. Нет выдуманной replay/cancellation history. |
| `issue174_capture_prune_matrix_test.go` | Штатные publication A/reservation B, read/stream/настоящий READONLY, точный порядок verifier, потерянный COMMIT и нечитаемый settlement, целостность прежнего receipt и смена owner после observation. Меняются только две собственные prune-таблицы. |

Префиксы в `backend/local-engine-go/coverage/issue174-programme-2026-11-25-`:
`current-readers-prune-overlay-v1` (Windows) и
`linux-current-readers-prune-overlay-v2` (Linux). Каждый прошёл **293 события,
без ошибок и пропусков**, с точными immutable draft/runner/overlay hashes.
Счётчики включают root/subtest events. Это selected-test profile, его процент
не является package/module приёмкой. Verifier doubles доказывают только порядок
SQL metadata, а не native absence файлов или контейнеров.

Все четыре файла имеют каноническое Go-форматирование содержимого; prune-файл
сохраняет проверенные Windows CRLF bytes с отдельной CRLF/LF-only проверкой.
Прежние assertions и продуктовый код не менялись. Исправления oracles незавершённых
черновиков и удаление неиспользуемого import не засчитывают неудачные команды.
Интегрированы итоговые успешные неизменяемые входы.

[Полная v7 engine/native/race точка](issue174-engine-checkpoint-results-2026-11-25.RU.md)
остаётся отдельной. Не заявляются полный v8 процент, объединение профилей,
закрытие RF prerequisite, CN05.1/#173, завершение roadmap или ready PR.
Конечная программа не завершена; два предложения по архитектуре/удалению
по-прежнему ожидают решения.
