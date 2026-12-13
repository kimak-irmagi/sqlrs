# #174: промежуточная квалификация combined v15

Статус: полные engine и CLI кампании сохранены; native PostgreSQL, все пять
Liquibase roots, owned IO race и полный расширенный SQLite race прошли.
Отчёт собран 5 декабря; имена кампаний сохраняют дату 4 декабря.
Приёмка #174, C01/R01 и предпосылки RF остаются открытыми.

## Полные default-команды

| Область | Успешные test events / skip / failed test events | Covered / total | Процент | Квалификация |
| --- | --- | --- | --- | --- |
| Windows engine | 11519 / 57 / 0 | 16784 / 17552 | 95,6244% | Прошёл; каждый пакет не ниже 95% |
| Linux engine | 11336 / 53 / 0 | 16940 / 17703 | 95,6900% | Прошёл; каждый пакет не ниже 95% |
| Windows CLI | 2922 / 21 / 5 | 12118 / 12583 | 96,3045% | Команда failed: CN05.1 |
| Linux CLI | 2966 / 38 / 5 | 12222 / 12792 | 95,5441% | Команда failed: CN05.1; app ниже 95% |

Это независимые полные команды, без объединения focused/native/старых профилей
или разных ОС. Parent test events включены в счётчик. CLI содержит четыре
упавших leaf case и их parent, отдельно имеется failed package event.

Engine prepare: Windows 5533/5823 (95,0197%), Linux 5521/5809 (95,0422%).
Queue: 3963/4167 (95,1044%) на каждой ОС. Snapshot: Windows 93/96 (96,875%),
Linux 271/285 (95,0877%). Полный Linux-прогон включает SB01–SB02 через
неизменённую default-команду; отказ helper не доказывает native Btrfs success.

Windows CLI app: 4620/4816 (95,9302%); Linux app: 4785/5042 (94,9028%),
для 95% нужны ещё пять statements. Это открытый gate затронутого пакета,
который нельзя скрывать module-процентом CLI. Шесть неизменённых Windows CLI
leaf-пакетов также ниже 95%; полные per-line/package отчёты их сохраняют.
Изменённые CLI Go/test inputs этой ветки есть только в `internal/app`.

Engine report: `coverage/issue174-combined-controls-20261130-both.json`.
Default engine artifacts имеют префикс
`issue174-combined-2026-11-30-{windows|linux}-engine-v15-r1` в engine coverage.
CLI artifacts: `issue174-programme-2026-11-30-{windows|linux}-cli-v2` в CLI
coverage; metadata фиксирует фактический запуск 4 декабря независимо от даты capture.

## Исходники и доказательства выполнения

Engine: 791 Go/module inputs и 45 supporting inputs,
`coverage/programme-2026-11-29-combined-v15-build-sources.json`, SHA-256
`6f79900c20e42226b3475dd1974d11788ebb0469f7da3fbc7af9efce104c420b`.
CLI: 556 inputs, `coverage/cli-2026-11-30-v2-build-sources.json`, SHA-256
`ed897d2648f46df74acf76bebb5ae8db69a841a7730ef9a036570f6978de51e9`.
Оба runner проверяют inventory/hashes исходников. Assertions, общие CI пороги,
production dependency и продуктовые исходники во время квалификации не менялись.

Обязательный native PostgreSQL прошёл на тех же v15 inputs: один required root,
нулевые skip. Первый Liquibase native прогон прошёл два roots и отказал в трёх
после реальных timeout Docker Hub token request; он не квалифицирован.
4 декабря endpoint вернул HTTP 200; все пять required roots повторяются одной
командой без объединения с прежними двумя passes.

Первая Linux launch-попытка 4 декабря обнаружила исчезнувшую после перезапуска
временную установку Go. Native/race тесты в ней не запускались. Go 1.25.5
восстановлен из сохранённого архива в прежний путь; hashes архива и бинарника
совпадают с ранее квалифицированным prerequisite record. Квитанция:
`coverage/issue174-toolchain-restoration-20261204.json`. Go cache не переопределён.
Восстановленные R3 проверки: `issue174-combined-2026-12-04-linux-{mode}-v15-r3`.
Owned IO race прошёл два events без skip. Native R3 отказал во всех пяти roots
по реальным registry DNS timeout/EOF; substitute success не засчитывается.
SQLite race R3 прошёл 387 events до timeout 12m; квалификации нет. Селектор
теперь охватывает 881 events полного default inventory против 224 в прежнем
квалифицированном race source. Тот же селектор повторяется с бюджетом 45m;
тесты, selector, assertions и пороги покрытия не меняются. Budget analysis
сохранён отдельно от acceptance evidence.

Свежий сетевой probe из Go достиг настоящих token endpoint (200) и registry
без авторизации (ожидаемый 401). Все пять native roots повторяются одной
командой с префиксом `issue174-combined-2026-12-04-linux-native-liquibase-v15-r4`;
неизменённый race selector — `issue174-combined-2026-12-04-linux-race-v15-r4-45m`.
Native R4 квалифицирован: все пять точных roots прошли без skip/failure,
image inputs стабильны, JDBC проверен после выполнения. Это независимый текущий
workflow evidence, без объединения с R1/R3. Вместе с отдельным квалифицированным
PostgreSQL root все обязательные native roots прошли на v15.
Завершённые failure phases R4 заняли 218,38/289,89/228,26 секунды против
5,76/5,53/6,83 секунды полной default-команды. Достаточность 45m опровергнута
до завершения. Остановлено только точное дерево собственного процесса;
347 pass events и exit -15 сохранены как неквалифицированная диагностика.
Passing cases прерванной команды не переносятся в acceptance.
Тот же полный selector прошёл с измеренным watchdog 120m:
`issue174-combined-2026-12-04-linux-race-v15-r5-120m`. Все 881 ожидаемых events
прошли без skip/failure, exit 0; inventory совпал точно, гонок не обнаружено,
hashes исходников до и после совпали. Изменён только watchdog. Passing cases
прерванных команд и их покрытие не добавлялись.
Windows launchers ограничивают запросы против автоматического сна своими
потоками и фиксируют восстановление в соответствующих status receipts.

[Результаты 30 ноября](issue174-combined-qualification-2026-11-30.RU.md) сохраняют
прежнее прерывание во время сна системы и воспроизведение на тех же исходниках.
Failed/interrupted/launch-failed команды не получают acceptance credit.

Сводный машиночитаемый отчёт:
`coverage/issue174-current-qualification-20261204.json`. Все обязательные
native/race controls квалифицированы, все module rates выше 95%. Общая приёмка
остаётся false: открыты отказы CLI, порог его Linux app и предпосылки RF.
Архив `coverage/issue174-qualification-evidence-2026-12-04-v15.zip` сохраняет
замороженные inputs, сырые результаты, неуспешные попытки и документацию.
Его `.sha256` и `coverage/issue174-qualification-archive-20261204.json`
фиксируют digest и проверку каждого элемента.

## Незавершённые требования и размер ревью

Четыре CLI leaf failure остаются точно
`TestIssue89CNLiquibaseBlobArtifacts/{--searchPath,--search-path}/{split-defaults,equals-defaults}`.
Пользователь явно сохранил старые и новые требования и зависимость CN05.1 от
#173. C01 требует настоящей зависимости в qualification source set; Linux app
gate остаётся открытым. Search-path поведение здесь молча не реализуется,
assertions не меняются. GitHub перепроверен 4 декабря: #170, #171, #173, #174
открыты; read-only квитанция сохранена в coverage.

RF01 valid transferred/released reads и RF02 законно closed nonstart child
остаются нереализованными по правилу предпосылок утверждённого fixture-контракта.
См. [аудит исходников](issue174-rf-prerequisite-audit-2026-11-30.RU.md).
Успешные active-consumer refusals и module rate 95% их не закрывают.

Всё дерево слишком велико для одного удобного ревью.
[Предложение шести частей PR](issue174-pr-split-proposal-2026-12-04.RU.md)
сохраняет программу и её gates; разбиение не применялось. Завершение roadmap
и итоговое/ready PR description ждут фактической приёмки.
