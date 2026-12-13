# #174: IO собственных артефактов и контрольная точка 25–26 ноября

Статус: утверждённая граница IO и OA01–OA07 реализованы. Программа покрытия
продолжается; её минимальный порог 95% ещё не достигнут.

## Реализация и ревью

Service фиксирует одну закрытую пару FileOps/marker capability. Projection owner,
job/copy handles и cleanup сохраняют её. Проверка root, включая cached owner,
выполняется вне projectionMu. Factory effectiveconfig сохраняет выбранную capability
при создании, reopen и Close. Materialization CAS остаётся у собственной capability
Store; runtime/StateFS сохраняют отдельное владение. Исходные интерфейс FileOps и
реализация Native не изменены.

Новый ownership marker проходит запись, file sync, настоящий Close, platform
publication и directory sync до выдачи пригодного handle. Marked reopen проверяет
SQLite authority и marker bytes, затем завершает directory sync без перезаписи
marker и повторного business SQL. Windows сохраняет write-through publication
и прежний directory-sync no-op.

Ревью не выявило оставшихся P0–P2 реализации. Дополнительные утверждённые OA02/OA04
проверяют точные сохранённые байты pending/owner и неизменность полного inventory
при позднем отказе осмотра. Существующие тестовые файлы и assertions сохранены.
См. [утверждённый дизайн](issue174-owned-artifact-io-proposal-2026-11-25.RU.md).

## Зафиксированная полная и native контрольная точка: v9

Все команды ниже используют один набор из 772 Go/module-файлов, снимок
`programme-2026-11-25-owned-artifact-v9`, SHA-256
`966a441368e02f1e1925aca5dac8cd48a72d68d0b38e3c35eaac75c508ba4e98`.
На обеих ОС Go 1.25.5. Команды, environment, построчные профили, полные списки
skip и проверки исходников сохранены раздельно.

| Команда | Pass events | Skip | Fail | Покрытие модуля |
| --- | ---: | ---: | ---: | ---: |
| Windows, полный engine | 10405 | 57 | 0 | 16615/17611 = 94,3444% |
| Linux, полный engine | 10218 | 53 | 0 | 16768/17762 = 94,4038% |
| Linux, обязательные Liquibase Docker roots | 5 | 0 | 0 | отдельный native profile |
| Windows, PostgreSQL 17 native root | 1 | 0 | 0 | отдельная native команда |
| Linux, race выбора IO | 2 | 0 | 0 | отдельная race команда |
| Linux, прежний targeted race, лимит 12m | 224 | 0 | 0 | отдельная race команда |

Файловая матрица перечисляет фактический native call trace каждой ОС, включая
Windows readonly preparation и разную глубину предков; числа различаются по ОС.
Native-команды требуют все названные roots без skip. Байты JDBC и Docker image
IDs/digests проверены до и после. Пять Liquibase roots сохраняют
[прежние требования к native-наблюдениям](issue174-native-observation-map-2026-11-25.RU.md);
свидетельство этой точки дают свежие v9 receipts, а не прежний запуск.

Первый targeted race достиг package timeout 6m на `published-failure/commit`
и завершился с кодом 1. Он сохранён как failed diagnostic. Те же сценарии и исходники
прошли при единственном изменении команды — лимите 12m; queue занял 347,267 секунды.
Сообщений data race не было. Профили разных попыток, native/default-команд и ОС
не объединяются.

| Пакет ниже 95% | Windows | Linux |
| --- | ---: | ---: |
| prepare | 5502/5882 = 93,5396%; не хватает 86 statements | 5489/5868 = 93,5412%; не хватает 86 |
| queue | 3826/4167 = 91,8167%; не хватает 133 | 3827/4167 = 91,8407%; не хватает 132 |
| cmd/sqlrs-engine | 374/394 = 94,9239%; не хватает 1 | 374/394 = 94,9239%; не хватает 1 |
| snapshot | не ниже 95% | 268/285 = 94,0351%; не хватает 3 |

Дефицит рассчитан по целым весам statements с округлением требуемого числа вверх,
без округлённых gate checks. Модулю не хватает 116 Windows statements и 106 Linux
statements. Детальные блоки находятся в `.summary.json` и `.out` каждой команды.

## Квалифицированное тестовое дополнение: v10

Четыре канонических тестовых файла перенесены байт-в-байт после двух совместных
overlay-прогонов: **52 pass, без fail/skip на каждой ОС**, семь обязательных roots.
Полученный набор из 776 файлов — `programme-2026-11-26-owned-readers-v10`;
все прежние 772 Go/module-файла неизменны. Source-equivalence receipt задаёт
каждый новый файл и обе команды. Новый полный процент покрытия v10 не заявляется.

Дополнения проверяют OA02/OA04 retention; J02/P02 различение historical discard и
cancellation proof, отказ admission при незавершённом втором preview и отсутствие
current bindings; O01/O03 psql с cache и сохранённым планом. Последние сначала
создают настоящую SQLite/copy-filesystem publication, затем вызывают отмену или
отказ queue/store. Неизменные inputs используют state без повтора SQL; изменённый
файл вызывает replan до выполнения. Отказы сохраняют опубликованное владение
state/instance, не вызывают дальнейший SQL, replacement runtime или credential
activation. Metadata-контроли не объявляют native PostgreSQL либо physical absence.

Один development overlay не прошёл: новая task-observation фикстура применяла
одну порчу дважды, включая последующее чтение статуса. Исправленная фикстура
вводит отказ один раз; все assertions сохранены. Неудачные inputs/log и исправленные
inputs остаются воспроизводимыми. Итоговые дополнения достигают 40 ранее непокрытых
statements на каждой ОС: 23 planning reader, 13 manager, 2 binding, 1 first-session
reader, 1 session reader. Это диагностическое сравнение блоков, а не объединённый
profile либо приёмочный процент.

## Свидетельства и оставшаяся работа

[Source-equivalence receipt](../../coverage/issue174-owned-readers-source-equivalence-20261126.json)
и [архив](../../coverage/issue174-owned-artifact-evidence-2026-11-26-v10.zip)
содержат зафиксированные v9/v10 inputs, отдельные полные/native/race-команды,
итоговые overlays, failed diagnostics и SHA-256 manifests. Хеш архива сохранён
отдельным `.sha256` receipt.

Продолжать утверждённую программу по оставшимся реальным требованиям.
Удаление 47 statements unused reconciler по-прежнему требует отдельного решения;
живые reader/error-контракты сохранены. RF01 transferred/released histories и RF02
с законно closed nonstart остаются открытыми. Четыре CN05.1 сохраняют утверждённую
зависимость от #173; последний CLI refresh остаётся failed diagnostic. Завершение
roadmap и готовность итогового PR следуют после успешной приёмки программы.
