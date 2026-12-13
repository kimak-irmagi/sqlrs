# Дорожная карта Taidon

Этот план определяет порядок развития сценариев и компонентов, чтобы быстрее
дать полезный продукт и сохранить путь к командной работе в собственной
инфраструктуре, облачным и образовательным решениям.

---

## Цели и не-цели

### Цели

- Дать разработчикам быстро создаваемый, воспроизводимый экземпляр БД с приоритетом локальной работы
- Обеспечить единое ядро (движок и API) для всех вариантов развёртывания
- Обеспечить интеграцию CI/CD для командной работы
- Сохранить путь развития к совместному использованию через публичное облако и образовательным сценариям

### Не-цели (на старте)

- Полноценные расчёты и платежи для независимых организаций
- Одновременная поддержка множества СУБД
- Полноценное размещение IDE в браузере (VS Code)

---

## Обзор дорожной карты

```mermaid
gantt
    title Дорожная карта Taidon (высокий уровень)
    dateFormat  YYYY-MM-DD
    axisFormat  %b %Y

    section Основы
    Каркас Core API + Engine                  :done, a1, 2026-01-01, 30d
    Локальный runtime + lifecycle экземпляра   :done, a2, after a1, 45d
    Бэкенд snapshot ФС (overlayfs)            :done, a2fs, after a2, 20d
    Бэкенд snapshot ФС (Btrfs)                :done, a2b, after a2fs, 30d
    Бэкенд snapshot ФС (ZFS)                  :a2z, after a2b, 30d
    Адаптер Liquibase (применение миграций)   :done, a3, after a2b, 30d

    section Продуктовый MVP (локальный)
    CLI UX + детерминированные запуски        :done, b2, after a2, 45d
    Кэш состояний v1 (reuse states)           :done, b3, after a3, 45d
    Ограничения кэша (размер + eviction)      :done, b3g, after b3, 30d
    Git-aware CLI (ref/diff/provenance)       :done, b4, after b3, 30d

    section Team (On-Prem)
    Базовый shared control plane + policy      :c1, after b2, 45d
    Team connectivity и workflow adoption      :c0, after c1, 45d
    Базовый team deployment gateway            :c6, after c1, 30d
    Базовая работа с artefacts и audit         :c2, after c1, 45d
    Шаблоны интеграции CI/CD                  :active, c3, after c1, 30d
    Client contract slice users/orgs           :done, c4a, after c1, 20d
    Remote bootstrap + OIDC CLI auth slice     :done, c4b, after c4a, 20d
    Client/API slice remote source input sync  :done, c4c, after c4b, 15d
    Базовый auth + tenant access               :c4, after c1, 45d
    Масштабирование shared capacity            :c5, after c2, 30d

    section Облако (Sharing)
    Шаринг артефактов (immutable runs)        :d1, after c2, 45d
    Публичные read-only страницы              :d2, after d1, 30d
    Anti-abuse ограничения (rate/quota)       :d3, after d1, 30d

    section Исследования / Опционально
    Git-backed интеграция workspace            :o1, after d2, 45d
    PR automation и warmup workflows           :o2, after o1, 45d

    section Образование
    Модель курс/задание/сдача                 :e1, after d2, 45d
    Раннер автопроверки                       :e2, after e1, 45d
```

> Даты условны и показывают только порядок работ. План определяется этапами готовности.

---

## #173: поставка путей поиска (обновлено 2026-12-12)

Реализованы выбор путей поиска, точный захват зависимостей, имена ресурсов,
сохранённые привязки и смысловая идентичность кеша. Программа покрытия и
дополнение прошли отдельные полные прогоны движка Windows/Linux: 95,4883%
и 95,5582%, каждый из 31 пакета достиг 95%. Новые полные результаты CLI после ревью границ
подтверждают 95% каждого пакета обеих ОС. Новых пропусков нет. Прошли проверки
обычного выполнения и сравнения поведения настоящих процессов, все двенадцать
полных сочетаний публичных проектов.

Итоговое ревью исправило проверку отсутствующих кандидатов при разных написаниях
физического пути. Границы workspace и выбранного корня больше не зависят
от служебных дочерних имён, управляемых проектом.

12 декабря пользователь утвердил закрытие #173 после ревью PR, обязательного CI
и слияния. K2–K4/D04–D06 остаются обязательными непройденными случаями
восстановления #170 с полномочиями жизненного цикла #171; они больше не блокируют
эту поставку путей поиска. Живой внешний шлюз source_manifest не входит в публичный
объём. Новый предел сравнительной производительности или успех восстановления
не заявляются. Реализация и локальная проверка завершены. [PR #176](https://github.com/kimak-irmagi/sqlrs/pull/176) влит в `main`
коммитом `1cee541`; [CI прошёл все 18 заданий](https://github.com/kimak-irmagi/sqlrs/actions/runs/48944318641),
включая общий контроль покрытия: движок 95,1%, CLI 96,0%. #173 закрыта
12 декабря 2026 года.
См. [указатель приёмки](architecture/issue173-acceptance-checkpoint-2026-12-09.RU.md)
и [утверждённую границу](architecture/issue173-closure-boundary-2026-12-12.RU.md).

## #174: продолжение после #173 (2026-12-12)

Исходное дерево сохранено коммитом `db6c233`; изменения объединяются с `main`
после PR #176. Большая часть прежней программы уже вошла в #173. В остатке —
защита драйвера SQLite от panic, дополнительные проверки и утверждённые удаления
недостижимого кода. Полные отдельные проверки Windows прошли для `sqliteconn`
(205 событий, 97,30%) и хранилища SQLite (263 события, 95,81%), без ошибок
и пропусков. Полный пакет `sqliteconn` на Linux также прошёл 205 событий
с `-race`, без ошибок, пропусков и обнаруженных гонок. Это результаты
отдельных пакетов, а не приёмка всего движка.
[RA01–RA05](architecture/issue174-main-test-alignment-2026-12-12.RU.md)
утверждены и применены: целевые проверки дали 619 успешных событий без ошибок
и пропусков. Старые противоречия и повторные объявления устранены; обе
конфигурации завершения транзакции сохранены.
Полные проверки объединённого движка, применимость прежних результатов CLI,
настоящие процессы и гонки остаются открытыми. 2026-12-13 пользователь утвердил
[условия завершения](architecture/issue174-closure-boundary-2026-12-12.RU.md):
два исторических чтения RF01 остаются обязательными и непройденными в #171;
закрытая незапущенная попытка RF02 — в #170 с зависимостью от #171.
#174 остаётся открытой до ревью, полных проверок, успешного CI и слияния.
[Точная контрольная точка](architecture/issue174-main-integration-checkpoint-2026-12-12.json).

## #89 O5–O7: приёмка поставки (2026-11-14)

[Утверждённое сокращение расходов](architecture/issue89-measured-overhead-reduction.RU.md)
реализовано: O5 передаёт живую БД планирования первой рабочей сессии при точном
совпадении Source, O6 повторно использует подтверждённый inventory сервиса,
O7 передаёт закрытый результат через тот же exec. O5 сохраняет DB ID, clone,
generation, путь и операцию; private-capture очищается отдельно. Неясный COMMIT
не разрешает SQL, новую сессию или разрушительную очистку.

[PG01–PG10 и CP2](architecture/issue89-planning-db-handoff-tests.RU.md) проверяют
настоящие SQLite-переходы, положительный state-источник, запрос перед удалением,
защиту Source до файловых эффектов и запрет старой ссылке уничтожать БД.
Новые файлы O5: 471/476 операторов (98,95%); каждый файл не ниже 95%.
Исключение для общего покрытия #89/#174 сохраняется.

[Нативная квалификация](https://github.com/kimak-irmagi/sqlrs/actions/runs/43566256871)
на `28cfc25` прошла, включая физические DB ID/выделения, полный/частичный кэш,
известный отказ, неясную передачу и очистку. [Совокупная CT13](https://github.com/kimak-irmagi/sqlrs/actions/runs/43566888408)
завершила все восемь запусков / шестнадцать проверенных проходов. Средние
обычного текущего v2 — 51,512 с без кэша / 9,113 с с кэшем, настоящего v1 —
48,711 / 8,451, закреплённого старого v2 — 57,615 / 10,120: ускорение относительно
старого v2 на 10,59% / 9,95%, но отставание от v1 на 5,75% / 7,84%.
Исходные таймеры, данные, очистка и критерий скорости сохранены. Диагностический
результат не означает полной квалификации P01b. Пользователь
[принимает измеренные накладные расходы и разрешает merge](adr/2026-11-14-issue89-performance-acceptance-and-merge.md),
отменяя прежнее условие слияния #89 об отсутствии регрессии скорости.
#170–#174 остаются независимыми поставками. Все 15 заданий тестов/документации CI текущего
кода прошли; падает только общее покрытие (engine 79,4%, CLI 94,8%) с прежним
исключением.

## Промежуточный результат установки #89 (2026-11-07)

Журнал штатного контейнерного Liquibase устанавливается напрямую из
утверждённого конечного каталога; сохранён только точный переход с выпущенной
исходной схемы. NI01–NI08 и IC01–IC05 проходят на Windows и Linux UID 1001;
объединение блоков полных наборов даёт managedstore 96,41%, очереди 97,22%.
Полный модуль движка Windows и vet проходят. См.
[результаты установки](architecture/issue89-normal-path-storage-tests.RU.md).

Эти проценты описывают только этап установки, не расширенный затем пакет журнала.
Настоящие штатные операции подключены к рабочему исполнителю. Проверки Windows
и Linux UID 1000 проходят три шага, реальные данные снимков/кэша и очистку;
отдельные проверки известной ошибки/отмены также проходят. Подключены передача
и проверка JDBC в WSL. Утверждённые ограниченные правки подготовок внесены;
полные локальные прогоны и все платформенные задания регрессий прошли.
Пользователь явно разрешил исключение по общему покрытию для #89, перенеся
его повышение в #174 без изменения общих порогов CI. Приёмка скорости ещё открыта.
Подробности — в [состоянии исполнения](architecture/issue89-main-path-execution.RU.md).

Пробный прогон вне ноутбука проходит все три публичных примера. Полные парные
серии и независимые подтверждения завершены в Actions на закреплённом `668d505`;
приёмка скорости остаётся открытой. Обычные помощники Go проходят HC01–HC07:
174/174 операторов (100%); неизменный настоящий сценарий правильно размещён
в `_test.go`. Это не общее покрытие продукта и не завершение #89. См.
[результаты помощников](architecture/issue89-performance-actions-tests.RU.md).

Завершённые сравнения/подтверждения JHipster и MobilityData из 12 изменений
воспроизводят замедление v2 сверх контрольного шума. Приёмка скорости поэтому
заблокирована, а не просто ожидает зелёного сбора. Сравнение и подтверждение 102
изменений также собраны. Проект диагностики и DG01–DG12 / OT-DG01–OT-DG03 утверждены.
DC01–DC03 утверждены и проходят: Go-помощники — 98,0% (494/504), Node — 100% строк;
Linux vet проходит. Получение через API/подготовка из закреплённых исходников
TA01–TA05 также проходят после отдельного утверждения (32 Node-теста, обычные
помощники — 100% строк). Удалённый TA06/DG11 — следующий незавершённый этап.
См. [результаты](architecture/issue89-actions-performance-results-2026-11-08.RU.md).

EU01–EU06 и отдельная граница неясного exec утверждены. Измеряемый разбор только
в наблюдателе проходит малые регрессии/vet (Go 527/537, 98,1%; 34 Node-теста,
обычные помощники — 100% строк). Строгий разбор/прежние утверждения сохранены.
Уточнение EU04 о лишних полях утверждено и проходит с прежним удалением полей
(35 Node-тестов, 100% строк помощников). Настоящий повтор восьми запусков EU06
не завершён; малые проверки не устанавливают причину и не отменяют отказ по скорости.
Настоящий EU06 `42618850460` неполон: третий запуск под strace отказал с `trace_8`;
исходный отчёт сохранён. Закрытое уточнение контекста отказа и отдельные CX01–CX05
утверждены; малые проверки проходят (Go 544/554, 98,2%; 37 Node-тестов, 100% строк
обычных помощников). Настоящий CX05 не завершён. Новый формат трассы не допускается.
Настоящий CX05 `42632130376` подтверждает перенос контекста, но неполон на третьем
запуске: `trace_8 / pending_entry / other`, последний этап `oracle`. Исходный отчёт
сохранён; причина в продукте не установлена. Уточнение структуры начала отдельно
утверждено (зафиксировано 2026-11-10); PX01–PX05 затем отдельно утверждены. Метки
проходят малые Go/vet (579/589, 98,3%) и 39 Node-тестов (100% строк помощников).
Настоящий PX05 открыт; синтаксис/продукт/критерий скорости не менялись.
Настоящий PX05 `42665130138` неполон, но подтверждает `unknown_syscall / other`
в отказавшем пути начала pending. Отчёт сохранён. Грамматика неизвестных вызовов
с временем без установленной программы и отдельные UR01–UR07 утверждены (2026-11-10).
Полные малые Go/vet после согласованной правки UR01 проходят: 644/654 операторов
(98,47%; новые помощники 100%). Все 41 Node-тест проходят (100% строк помощников).
Настоящие UR06/UR07 ещё открыты; причина продукта не заявляется.
Последующий настоящий `42761268874` прошёл UR06 (0,08 с) и два обычных запуска,
но UR07 снова отверг неизвестную незавершённую запись третьего запуска. Исходный
отчёт сохранён; сведения о причине отказа отдельно утверждены (2026-11-10),
затем отдельно утверждены RD01–RD07. Реализация меток проходит полные малые
Go/vet (703/714, 98,46%; новые помощники 100%) и 43 Node-теста (100% строк
помощников). Настоящий RD07 открыт; строгие отказы/прежние проверки не менялись.
Все регрессии CI `42761251963` прошли,
кроме общего покрытия.
Настоящий RD07 `42772724450` подтвердил `fallback / empty / none / arity` третьего
запуска под strace. Исходный неполный отчёт сохранён; причины продукта ещё нет.
Узкое правило недоступного начала только с выходом, UE01–UE07 и две точечные
правки старых тестов утверждены и реализованы. Малые Linux Go/vet проходят
с 98,48%, Node — 44 теста (100% строк помощников); настоящий UE07 и причина
продукта ещё открыты. Все регрессии CI `42772612811` прошли, кроме общего покрытия.
Настоящий UE07 `42782782114` прошёл разбор трассы, но отказал в сводке `clock`
третьего запуска; исходный отчёт сохранён. Все регрессии CI `42782733993` прошли,
кроме общего покрытия. Закрытые сведения об отказе времени и CW01–CW07 утверждены
и реализованы: малые Linux Go/vet 98,55% (новые помощники 100%), 46 Node-тестов
(100% строк помощников). Настоящий CW07 открыт; допуск времени/продукт не менялись.
Настоящий `42789132449` установил точный отказ наблюдателя: duration_mismatch,
−9 нс на 73,67 с. Исходный отчёт сохранён; все регрессии CI `42789081930` прошли,
кроме общего покрытия. Ограниченное сопоставление измеряемого режима и отдельные
MC01–MC08 утверждены и реализованы: малые Linux Go/vet 98,58% (новые помощники
100%), 49 Node-тестов (100% строк помощников). Настоящий MC08 `42802379397`
завершил восемь запусков/16 проходов: все проверки данных/очистки успешны;
исходный отчёт и [анализ](architecture/issue89-diagnostic-results-2026-11-10.RU.md)
сохранены. Обычное замедление v2 сохраняется. Разное влияние трассировки на версии
не позволяет считать её полные времена приёмкой; точная полная причина и
исправление ещё открыты. Все регрессии CI `42802317646` прошли, отказало только
общее покрытие. Строгие помощники, измерение продукта и критерий скорости прежние.

После обсуждения полных свидетельств пользователь выбрал убрать доказанную
повторную работу, измерять затраты конкретного кода и повторить сравнение, а не
сначала дорабатывать категории strace. В [проверенном проекте компонентов](architecture/issue89-cost-attribution-and-trimming.RU.md)
описаны O1–O4, запись по явному включению и контроли до/после и с записью/без неё.
Компоненты и отдельно проверенные [CT01–CT14](architecture/issue89-cost-attribution-and-trimming-tests.RU.md)
явно утверждены. O1–O4 реализованы. Actions `42945061658` проходит настоящие
проверки flush/переиспользования, количества/данные/очистку трёх шагов и кэша
с записью и неизменённый полный обычный prepare. Корни заданий и закрытый сбор
подключены; новые каталог/расчёт/разбор отчёта проходят 69 Node-тестов с покрытием
этих помощников 100% строк. Окончательное уточнение передачи фаз помощника/стоимости
выдачи отчёта утверждено вместе с DT01–DT08 и ограниченными OT-CT05–OT-CT08.
Запись/закрытый сбор/независимая проверка подробностей реализованы, обычные тесты
проходят. Настоящий `42964091822` подтвердил часы обоих помощников, полные фазы
трёх шагов/кэша, переиспользование/данные/очистку и неизменённый обычный prepare.
Утверждённая DT-C1 подняла новый разбор сборщика с 50/54 до 54/54 операторов (100%);
обычные тесты/vet проходят.
Запуск сравнения четырёх вариантов подключён: чистые помощники — 100%, все 82
Node-теста проходят. Короткий CT13 `42967877614` на одной VM завершил восемь
запусков до/после/с записью/без неё / 16 проверенных проходов.
[Разбор с привязкой к исходникам](architecture/issue89-cost-results-2026-11-11.RU.md)
показывает около 1 с выигрыша O1–O4 без кэша, но отставание от настоящей v1
на 18,00% без кэша / 20,83% с кэшем. Полная приёмка скорости заблокирована.
Первый отказ HTTP CI с BUSY на Windows сохранён; неизменённое задание прошло
в попытке 2, локальный тест — 20 повторов. Красный только общий порог покрытия;
исправление причины конкуренции не заявляется. Завершение или готовность
к слиянию не заявляются.

Ограниченное объединение настоящего наблюдения завершения/удаления теперь
утверждено на уровне компонентов, как и CPR01–CPR09 с ограниченными OT-CPR01–03.
Runtime/координатор подключены; точечные проверки подтверждения/журнала и все
83 проверки Node проходят. Новые помощники подтверждения runtime и проверяющий
prepare покрыты на 100% операторов. Настоящий Actions `42994708398` на `d4d9ccf`
прошёл все проверки CPR/prepare/кэша/известной ошибки/очистки. Все регрессии CI
`42994686911` проходят; красный только оговорённый общий порог покрытия. CT13
`43000348314` не завершён после шести запусков на втором старом v2; исходный
отчёт сохранён. Неизменённый полный повтор `43002214752` завершил восемь запусков /
16 проходов на том же кандидате. [Сохранённый разбор](architecture/issue89-cost-results-2026-11-11.RU.md#завершённый-повтор-ct13-после-объединения-проверок)
показывает выигрыш 2,513 с / 4,31% без кэша к старому v2 и на 35 команд Docker
меньше, но +15,77% без кэша / +19,78% с кэшем к настоящей v1. Скорость блокирует
#89; полной приёмки P01b или готовности к слиянию нет. Переиспользование БД после
планирования отличается от v1; выбор следующего объёма ещё обсуждается,
новых полномочий реализации нет.
Все регрессии CI `42665129132` проходят, кроме
прежнего общего порога покрытия.

Утверждённая [полная шкала](architecture/issue89-complete-timeline.RU.md)
связывает настоящее принятие/worker, обе БД, шаги и публикацию с независимо
прочитанным окном API. Hosted probe `43058276396` на `08b3816` прошёл native
Linux prepare и старые регрессии. Переносимые помощники сборщика — 100%
операторов; 96 Node-тестов проходят, новые отчёт/шкала — 100% строк/функций.
Далее прежний повтор CT13; сходящаяся сумма сама по себе не классифицирует всё
собственное время участков кода и не выполняет критерий скорости.

Это продвижение отправленного черновика PR, не завершение #89 или слияние.
Итоговые проверки текущего коммита и согласованное
повторное сравнение скорости с v1 ещё предстоят. Вынесенные восстановление,
SQLite, поиск и общее покрытие остаются в #170–#174; их готовность не заявляется.

## Статус (на 2026-10-21)

- **Реализовано локально; ожидаются CI исходников и слияние
  ([#159](https://github.com/kimak-irmagi/sqlrs/issues/159), пределы объявлений)**:
  исходные поля имеют отдельный предел 256 КиБ, а полный нормализованный документ
  проверяется на размер до 4 МиБ перед копированием и кодированием. Пределы
  диагностики и канонических значений, формат JSON не меняются. Композиция
  учитывает шаг до копирования и сохраняет категории ошибок размера. Полный
  набор модуля, статический анализ, чистый потребитель и независимые эталоны
  проходят. Покрытие — 5121/5338 (95,93%) всего, 868/898 (96,66%) в затронутых
  рабочих файлах и 72/72 (100%) в новом счётчике. Прежний отказ NTFS/USN в
  Windows-прогоне гонок воспроизведён на чистой базе; этот прогон не считается
  успешным. См. [результаты](architecture/runtime-go-declaration-limits-tests.RU.md).
  Неизменяемый выпуск и публичное получение отдельно ведутся в
  [#160](https://github.com/kimak-irmagi/sqlrs/issues/160).

- **Опубликовано в [Runtime Go v0.7.0](https://github.com/kimak-irmagi/sqlrs/releases/tag/backend/libs/runtime-go/v0.7.0)
  ([#156](https://github.com/kimak-irmagi/sqlrs/issues/156), преобразование произвольной командой)**:
  атомарная рабочая функция `schemas/sqlrs.BuildExecutionTransform` связывает
  прежнее описание выполнения и упорядоченные входы без вымышленного SQL,
  второго описания команды или типа результата. Локально прошли полный набор
  модуля, статический анализ, независимые эталоны и весь внешний потребитель
  с обязательной проверкой самодостаточности отдельного файла. Покрытие нового
  кода — 33/33 (100%); модуля — 4991/5208 (95,83%). Прежний код Go, эталоны
  и задания CI не изменены. См. [проверки и результаты](architecture/runtime-v2-execution-transform-tests.RU.md).
  Отдельная публикация предварительной и окончательной версий
  [#157](https://github.com/kimak-irmagi/sqlrs/issues/157) завершена: прежний workflow,
  без PR только ради версии и отдельного рабочего дерева для публикации.

- **Опубликована [Runtime Go v0.6.0](https://github.com/kimak-irmagi/sqlrs/releases/tag/backend/libs/runtime-go/v0.6.0)
  ([#151](https://github.com/kimak-irmagi/sqlrs/issues/151))**: предварительная
  и окончательная версии используют проверенный исходный коммит
  `bf161c7cb6bf54b1ae6f8614e452963a5ddad36f`. Прежний ручной workflow разделяет
  инструментарий H и исходники S и проверяет публичное получение модуля.
  [Окончательная публикация прошла](https://github.com/kimak-irmagi/sqlrs/actions/runs/38940269083);
  выпуск опубликован 16 октября 2026 года. Это не публикация #156.

- **Слито в [PR #152](https://github.com/kimak-irmagi/sqlrs/pull/152);
  [CI после слияния успешен](https://github.com/kimak-irmagi/sqlrs/actions/runs/38886272700)
  ([#150](https://github.com/kimak-irmagi/sqlrs/issues/150), схема среды выполнения)**:
  в существующий модуль Runtime Go добавлены фиксированная схема, типизированные
  атомарные Build/Parse и неизменяемые средства чтения канонического дерева.
  Локально прошли полный набор модуля, независимые эталоны, случайные входы
  и чистый потребитель через файловый прокси. Покрыто 648/652 новых операторов
  (99,39%) и 4948/5175 всего (95,61%); каждый новый файл покрыт выше 95%.
  Первый коммит PR `fc808d0` прошёл все 15 задач CI, включая поиск гонок в Linux
  и проверки Runtime на трёх ОС. Исправления ревью усиливают проверки изменения
  отпечатка и обновления кэша; проверенные изменения слиты как 892a5007.
  Исполнитель, чтение источников и допуск к повторному использованию State
  этим модулем не реализуются. Отдельная задача неизменяемого выпуска
  [#151](https://github.com/kimak-irmagi/sqlrs/issues/151) завершена в v0.6.0.

- **Выпущено в [Runtime Go v0.5.0](https://github.com/kimak-irmagi/sqlrs/releases/tag/backend/libs/runtime-go/v0.5.0)
  ([PR #148](https://github.com/kimak-irmagi/sqlrs/pull/148),
  [#146](https://github.com/kimak-irmagi/sqlrs/issues/146),
  [#147](https://github.com/kimak-irmagi/sqlrs/issues/147), канонический
  результат разрешения)**: результат разрешения, поставщик
  файлов рабочего каталога и файловый кеш с SQLite теперь используют одну
  каноническую идентичность, привязанную к схеме. Параллельного старого
  интерфейса нет; прежние кеш-записи со строковыми полями отклоняются.
  Добавлены эталоны типизированного формата и кеша, отдельная проверка
  потребителя версии 0.4.0, проверки CI с фаззингом, а также
  заметки к выпуску. В модуле runtime-go проверено 4297 из 4523 операторов
  (95,003%). Теги предварительного и окончательного выпусков указывают на
  один проверенный коммит `bde7192e`. Проверки выпуска, получение модуля и
  контрольных сумм через публичный прокси, тесты независимого потребителя и
  проверка происхождения прошли успешно.

- **Выпущено в Runtime Go v0.4.0
  ([#138](https://github.com/kimak-irmagi/sqlrs/issues/138),
  [#139](https://github.com/kimak-irmagi/sqlrs/issues/139), внешний conformance
  facade Runtime v2)**: `runtime-go/schemas/conformancev1` теперь предоставляет
  стабильную, не предназначенную для production поверхность fixtures для внешней
  проверки контракта. Она охватывает role-specific builders и observations,
  declaration helpers, детерминированную fail-closed валидацию, композицию
  extensions, disclosure и точную границу экспортируемого API. Standalone
  consumer содержит только исходники; CI создаёт временный модуль и публикует в
  локальный proxy нейтральную версию `v0.0.0-pr.0`. Release validation принимает
  будущие RC и GA версии v0 с произвольными minor/patch и динамически выбирает
  release notes, поэтому обычные выпуски больше не требуют правок тестовых
  fixtures. Неизменяемый выпуск проверен через публичные module proxy и checksum
  database. Общее покрытие Runtime v2 составляет 95,5%; schemaauthor и его
  неизменяемая внутренняя модель схем покрыты на 100%.

- **Реализация завершена, ожидается PR
  ([#137](https://github.com/kimak-irmagi/sqlrs/issues/137), CLI compatibility
  Runtime v2)**: контракт `runtime-go/composition` из закрытой #109 опубликован
  в неизменяемой v0.3.0. CLI теперь закрепляет эту публичную версию и добавляет
  bounded atomic string-only YAML adapter, а также эксклюзивную prepare-only
  границу translated/`legacy_only`. Canonical workspace-relative source IDs,
  provenance image/default, typed-nil и hostile provider adapters,
  классификация run aliases и неизменяемость результата fail closed, не меняя
  текущее выполнение `plan`/`prepare`/`run`. L01-L13 проходят при package
  coverage 100%; полный CLI suite и public-module тест с `GOWORK=off` успешны.

- **Реализация завершена ([#110](https://github.com/kimak-irmagi/sqlrs/issues/110),
  persistence Runtime v2)**: local engine теперь устанавливает защищённое
  параллельное SQLite-пространство `runtime_v2_*` для неизменяемых логических
  состояний и provenance, заменяемых записей resolution cache и ограниченно
  постраничных физических materializations. Recipe и relative lineage
  восстанавливаются после перезапуска; строгие readers повторно вычисляют
  публичные идентичности Runtime v2 и закрываются при повреждении. Закреплённый
  заполненный fixture `v0.1.1-rc.6` доказывает сохранность legacy-строк, данных
  очереди и посторонних объектов при upgrade, а также работоспособность legacy
  CRUD. Публичный resolver владеет единым непрозрачным codec `CacheRecord`,
  байтово совместимым с v0.2 и предназначенным для runtime-go v0.3.0. Дефолтный
  путь prepare/run остаётся legacy до отдельного cutover. Покрытие пакетов
  resolver, DTO и SQLite составляет 95,1%, 97,7% и 95,0% соответственно.

- **Сделано и опубликовано
  ([#130](https://github.com/kimak-irmagi/sqlrs/issues/130),
  [#131](https://github.com/kimak-irmagi/sqlrs/issues/131), canonical-контракт
  Runtime v2)**: `sqlrs.runtime.v2.canonical.v1` теперь сосуществует с
  неизменяемым legacy-v2 через раздельные типы, домены, декодеры,
  schema-bound builders, типизированные structured values и поля, пересчитывающие
  envelopes, disclosure-aware explanations, canonical-композицию extensions и
  identity производного состояния. Версионированный embedded conformance bundle
  имеет независимый Node verifier и detached digest. CI потребляет staged module
  zip через file-backed proxy без `replace`; публикация RC/GA создаёт
  content-addressed attestation с source SHA и требует продвижения того же
  commit. Покрытие core составляет 95,1%. Implementation issues #130 и #131
  закрыты PR #135. Issue [#133](https://github.com/kimak-irmagi/sqlrs/issues/133)
  завершила exact-commit validation и public-proxy/checksum публикацию
  неизменяемых same-commit `v0.3.0-rc.1`/`v0.3.0` из commit `6e60578c`.

- **Сделано и опубликовано ([#108](https://github.com/kimak-irmagi/sqlrs/issues/108), [#124](https://github.com/kimak-irmagi/sqlrs/issues/124), declarations и resolver Runtime v2)**: публичный nested-модуль содержит строгие версионированные unresolved declarations, квалифицированные провайдером resolved extensions, детерминированную композицию, role-complete dispatch resolver по полному tuple, ограниченный restart-safe cache, консервативное разрешение workspace-файлов и проверенное content-addressed acquisition. Digest и native continuity evidence фиксируются как единый проверенный snapshot. Утверждённые revisions NTFS, APFS, ext4, XFS и Btrfs допускают дешёвую revalidation; неизвестные и overlay-файловые системы повторно хешируются. На Windows корень store должен быть заранее создан, принадлежать текущему владельцу и не иметь broad write ACL; reparse и linked objects отклоняются. Killed-writer тесты проходят каждую границу публикации cache/artifact. Покрытие пакетов core и resolver отдельно достигает минимальных 95%. Неизменяемая версия `v0.1.0` отозвана; контракты доступны из опубликованной runtime-go v0.3.0.

- **Сделано (усиление legacy coverage и CI)**: объединённое кроссплатформенное
  покрытие теперь составляет 95,3% для local engine, 95,0% для CLI и 95,1%
  суммарно. CI обеспечивает минимальные 95% для engine и CLI, включает native
  PostgreSQL suite для managed access и держит под регрессией cache diagnostics
  и Linux Btrfs boundaries. Workflow actions используют Node 24, Go cache в
  монорепозитории получает явные dependency paths, а Linux jobs закреплены на
  Ubuntu 24.04.

- **Сделано ([#107](https://github.com/kimak-irmagi/sqlrs/issues/107), Runtime v2
  semantic core)**: отдельный модуль `backend/libs/runtime-go` теперь задаёт
  версионированные resolved identities, provenance, каноническое SHA-256
  выведение состояний, recipe и relative lineage, строгую JSON-валидацию и
  стабильные structured errors. Зафиксированные golden vectors проверяются
  внутри процесса, в новом процессе и независимым Node.js encoder. Точные
  boundary-, factory-sensitivity-, physical-metadata- и fuzz-seed-тесты
  выполняются в PR CI; настроены Linux race/dependency gates и scheduled/release
  fuzz campaigns. Покрытие модуля составляет 97,1%.

- **Локальная реализация завершена (служебная идентичность БД, 2026-09-16)**:
  реализованы защищённый переход при запуске, постоянная lineage, связанное с
  идентичностью планирование/кэш, закрытые секреты, нативный SCRAM SQL/репликации,
  prepare/run/delete и точное возобновление прерванной активации. Пройдены Sakila,
  Chinook и Liquibase на PostgreSQL 17, повторный кэш и пересоздание физической
  базы;
  затронутые пакеты достигли минимума покрытия 95%. До слияния PR #106 ожидает
  итогового CI и отдельной приёмки совместимости izess. Замена потерянного runtime
  не поддерживается: доступ закрывается. См. [отчёт тестов](architecture/managed-database-identity-tests.RU.md).
  Общие фикстуры prepare/HTTP используют SQLite в памяти для ускорения покрытия;
  проверки постоянного хранения и восстановления сохраняют настоящие файлы.
  Чтение кэша через другое имя образа сравнивает неизменяемые digest и использует
  сохранённый путь снимка. Регрессия и полные Windows/Linux-наборы с настоящим
  PostgreSQL проходят; свежее общее покрытие prepare вне sandbox — 95,26%.
  Исправления ревью обеспечивают очистку после отмены, повтор неопубликованного
  снимка после retirement владельца и отдельные блокировки доступа экземпляров,
  чтобы долгие команды не блокировали другие БД. Регрессия и повтор на настоящем
  PostgreSQL проходят; текущее покрытие access — 95,6%, prepare — 95,3%.

- **Сделано**: локальная поверхность API (health, config, names, instances, runs,
  states, prepare jobs, tasks), локальный runtime и lifecycle, end-to-end pipeline
  init/prepare/run, хранение job/task и события, абстракция StateFS, базовая часть
  state cache и ретеншн, локальная CLI-поверхность (`sqlrs init`, `sqlrs config`,
  `sqlrs ls`, `sqlrs status`, `sqlrs plan:psql`, `sqlrs plan:lb`, `sqlrs prepare:psql`,
  `sqlrs prepare:lb`, `sqlrs run:psql`, `sqlrs run:pgbench`, `sqlrs rm`), WSL
  WSL init flow (включая установку nsenter), логирование instance-delete.
- **Отложено (names follow-up)**: более глубокие workflows вокруг runtime names
  и любая alias-to-name связка намеренно вынесены за пределы M2 local DX; текущие
  list/get names уже входят в local engine baseline, но более богатая оркестрация
  names отложена.
- **Сделано (ФС)**: заглушка snapshot на overlayfs (copy) и бэкенд снимков на Btrfs.
- **Сделано (PR #37-#41, hardening)**: добавлены release happy-path e2e сценарии
  для Chinook/Sakila с расширением матрицы (включая Btrfs), поведение
  `init --btrfs` выровнено между Linux и Windows, Windows WSL/docker probe
  встроен в release-проверки, усилена детерминированность output/workspace.
- **Сделано (release identity)**: RC-бандлы содержат полный исходный tag в CLI,
  native engine и встроенном WSL engine, а нерелизные сборки остаются `dev`.
- **Сделано (MVP command surface)**: локальный MVP-набор команд стабилен вокруг
  `init/config/ls/status/plan/prepare/run/rm`; legacy-нейминг команд в
  документации считается устаревшим.
- **Сделано (bounded cache core)**: локальный engine уже поддерживает
  `cache.capacity.*` конфиг, strict enforcement перед/после snapshot-фаз,
  детерминированный eviction неиспользуемых leaf-states и structured errors
  при нехватке места.
- **Сделано (bounded cache hardening)**: операторская диагностика для local
  профиля уже входит в публичную CLI-поверхность через `sqlrs status`,
  `sqlrs status --cache` и `sqlrs ls --states --cache-details`; persisted
  `size_bytes` metadata и отдельный release cache-pressure сценарий тоже уже
  на месте.
- **Сделано (M2 alias execution baseline)**: repo-tracked prepare и run aliases
  теперь обслуживают `sqlrs plan <ref>`, `sqlrs prepare <ref>` и standalone
  `sqlrs run <ref> --instance ...` через `*.prep.s9s.yaml` и
  `*.run.s9s.yaml` files, с exact-file escape через trailing `.`, cwd-relative
  alias-ref resolution, alias-file-relative file-bearing paths и смешанной raw
  и alias-композицией `prepare ... run` с guardrails вокруг `--instance`.
- **Сделано ([#95](https://github.com/kimak-irmagi/sqlrs/issues/95), разрешение
  префикса instance для run)**: standalone raw, alias и ref-backed команды
  `run` принимают регистронезависимые шестнадцатеричные префиксы instance ID
  длиной 8+ символов. CLI сохраняет точные совпадения ID/name, отклоняет
  отсутствующие или неоднозначные префиксы и отправляет канонический полный
  instance ID в run endpoint.
- **Сделано (M2 alias inspection baseline)**: CLI теперь включает
  `sqlrs alias ls` и `sqlrs alias check [<ref>]` с ограниченной scan scope,
  дефолтом `cwd + recursive`, явными `--from` / `--depth`, статической
  валидацией как для scan mode, так и для single-alias mode, и reporting-ом
  invalid entries для битых alias-файлов.
- **Сделано (M2 alias authoring + advisory discovery baseline)**: CLI теперь
  также включает `sqlrs alias create` и `sqlrs discover --aliases`, включая
  copy-paste команды создания alias, ограниченный обход workspace с progress
  reporting, human/JSON rendering и общие alias/discover heuristics для
  текущего среза репозитория.
- **Сделано (M2 generic discover analyzers)**: `sqlrs discover` теперь работает
  как registry-driven multi-analyzer advisory surface с additive-выбором
  `--aliases` / `--gitignore` / `--vscode` / `--prepare-shaping`, стабильным
  default-запуском по всем shipped analyzers, analyzer-grouped human/JSON
  output, failure isolation и shell-aware follow-up командами для исправлений в
  `.gitignore` и YAML schema mapping sqlrs в `.vscode/settings.json`.
  Рекомендации extensions и более глубокий input-graph shaping отслеживаются в
  [#90](https://github.com/kimak-irmagi/sqlrs/issues/90) и
  [#91](https://github.com/kimak-irmagi/sqlrs/issues/91).
- **Сделано (CLI maintainability PR4 stage pipeline)**: direct и alias-backed
  flow для `plan` / `prepare` в `internal/app` теперь разделяют один
  package-local stage pipeline для image resolution, kind-specific binding,
  terminal invocation и cleanup handling, что убирает дублирование
  orchestration без изменения публичного CLI-контракта.
- **Сделано (CLI maintainability PR5 split WSL init)**: WSL-backed local init
  в `internal/app` теперь разрезан на helper-ы bootstrap, storage и
  mount-finalization, shared WSL path conversion вынесен из `app.go`, а
  прежнее поведение `init local`/`resolveWSLSettings`/cleanup spinner
  удерживается под targeted regression tests.
- **Сделано (M2 shared inputset + diff path baseline)**: CLI теперь включает
  `sqlrs diff --from-path/--to-path` для `prepare:psql` и `prepare:lb`, а
  `prepare`, `plan`, `run`, `diff` и `alias check` теперь разделяют единый
  kind-specific слой `internal/inputset` для file-bearing semantics и локального
  closure collection по `psql`, `liquibase` и `pgbench`.
- **Сделано (M2 diff ref-mode hardening)**: разрешение worktree в ref-mode
  теперь сохраняет caller cwd через symlinked paths, а `psql` include semantics
  остаются как в `psql` (`\i` / `\include` от cwd команды, `\ir` /
  `\include_relative` от директории включающего файла). CLI также сохраняет
  `worktree` как режим ref по умолчанию, пока явные чтения `blob` не сравняются
  безопасно с этой файловой семантикой.
- **Сделано (M2 bounded local `--ref` baseline)**: `sqlrs plan` и
  `sqlrs prepare` теперь поддерживают bounded local `--ref` чтение и для raw,
  и для alias-backed flow, с projected-cwd semantics, выровненной с
  `sqlrs diff`, общим владением repo/ref/worktree handling в `internal/refctx`
  и общим filesystem-aware alias-target resolution в `internal/alias`. В этом
  первом публичном slice `worktree` остается ref-mode по умолчанию, а
  `prepare --ref` пока остается только в watch mode.
- **Сделано (baseline M2 provenance + cache explain)**: single-stage local
  `plan` / `prepare` теперь поддерживают JSON side artifacts через
  `--provenance-path` для raw, alias-backed и bounded `--ref` flow; CLI также
  включает read-only `sqlrs cache explain prepare ...` с теми же
  raw/alias/ref binding semantics, отдельный local engine endpoint
  `POST /v1/cache/explain/prepare` и regression coverage для hit/miss,
  rendering и binding parity. Более конкретные причины cache miss и отдельные
  accepted/canceled outcomes для provenance отслеживаются в
  [#92](https://github.com/kimak-irmagi/sqlrs/issues/92) и
  [#93](https://github.com/kimak-irmagi/sqlrs/issues/93).
- **Сделано (baseline M2 standalone `run --ref`)**: standalone local
  `run`, `run:psql` и `run:pgbench` теперь поддерживают bounded `--ref`
  чтение и для raw, и для alias-backed flow, переиспользуя существующие
  projected-cwd ref context и inputset semantics; на CLI boundary также
  режется ref-backed `prepare ... run`, пока не будет принят отдельный
  composite design.
- **Сделано (release alias/workspace coverage)**: release/e2e сценарии теперь
  гоняют repo-tracked prepare aliases для примеров Chinook, Sakila и
  Liquibase/JHipster, удерживая alias/workspace conventions под валидацией.
- **Сделано (CLI alias coverage hardening)**: регрессионные тесты `internal/alias`
  закрыли оставшиеся ветки create, resolve и scan, доведя coverage CLI alias
  package выше минимального порога в `go test --cover ./...`.
- **Сделано (remote users/orgs client/API contract slice)**: CLI теперь имеет
  remote-only flow для `sqlrs user me`, `sqlrs user register`,
  `sqlrs user create`, `sqlrs org create`, `sqlrs org ls` и `sqlrs org get`,
  опирающийся на задокументированный OpenAPI contract для users/organizations.
  Slice сознательно не включает поддержку local engine и server-side
  persistence/provider implementation. Actionable guidance для регистрации и
  remote-profile errors отслеживается в
  [#94](https://github.com/kimak-irmagi/sqlrs/issues/94).
- **Сделано (remote bootstrap и generic OIDC CLI auth slice)**: `sqlrs init
  remote <endpoint>` теперь обнаруживает installation identity, canonical
  control/request endpoints и enabled providers без ручного client ID или
  token. `sqlrs auth login <provider>` получает versioned public OIDC config,
  использует advertised authorization/token/revocation endpoints с PKCE и RFC
  9207 issuer binding, хранит installation-scoped session в OS credential store
  и безопасно переключает root/candidate profile на возвращённый canonical
  organization endpoint. Confidential client secret не распространяется.
  Legacy `--url`/`--token` и чтение `oidcSession` сохранены для миграции.
  Серверная реализация bootstrap отслеживается в
  [izess#122](https://github.com/kimak-irmagi/izess/issues/122).
- **Сделано (обнаружение провайдеров входа в CLI, [#162](https://github.com/kimak-irmagi/sqlrs/issues/162))**: после успешного сохранения конфигурации `sqlrs init remote` без токена показывает опубликованные сервером ID провайдеров и команды входа. `sqlrs auth providers` получает актуальный публичный список для выбранного профиля или разового переопределения endpoint, в том числе с префиксом организации; человекочитаемый и JSON-вывод детерминированы. Список не кэшируется и не сохраняется, запрос не затрагивает учётные данные. Новые функции получения списка и вывода, а также общий обработчик публичного ответа имеют 100% покрытие в соответствующих наборах тестов.
- **Сделано (remote source input sync client/API slice)**: OpenAPI contract и
  CLI теперь поддерживают remote source-input synchronization для remote
  `prepare`, `plan` и `cache explain prepare` flow. Клиент добавляет bounded
  `source_manifest`, обрабатывает recoverable `source_inputs_missing`,
  загружает запрошенные blob-ы через `/v1/source-blobs/sha256/{digest}`,
  испускает typed sync events, которые отображаются verbose lines в stderr или
  delayed interactive spinner (normal non-TTY остаётся silent), учитывает
  per-profile `sourceSync` policy и использует выбранный ref filesystem для
  ref-backed prepare stages.
  Поведение local profile не меняется. Production handshake теперь также
  передает абсолютные client coordinates `root_path`/`work_dir`, сохраняет
  абсолютные public prepare arguments, использует отдельный 15-минутный
  source-transfer timeout и работает с gateway-owned admission projection без
  изменения CLI syntax. Remote path binding изолирован от local WSL config,
  поэтому Windows host paths не преобразуются ошибочно в `/mnt/...`.
  Upload progress сообщает фактически переданные bytes на bounded checkpoints,
  stable unique-upload ordinals и final transferred-byte total и идентифицирует
  files только workspace-relative path и shortened digest. Дефект trust boundary
  для remote Liquibase executable отслеживается в
  [#89](https://github.com/kimak-irmagi/sqlrs/issues/89).
- **В работе (базовый CI-template слой)**: GitHub Actions release/e2e пайплайны
  уже активны; более широкие team-шаблоны (например, GitLab и on-prem варианты)
  ещё впереди.
- **Отслеживаемая незавершённая реализация**: владение remote Liquibase
  executable (#89), расширенные discover analyzers (#90/#91), конкретные
  объяснения cache miss (#92), asynchronous provenance outcomes (#93) и
  actionable users/orgs error guidance (#94). Прямые ссылки собраны ниже.
- **Запланировано**: ZFS snapshot backend, опциональная VS Code интеграция,
  team on-prem baseline, облачный sharing, образование.

---

## Отслеживаемая Незавершённая Работа

- [#89](https://github.com/kimak-irmagi/sqlrs/issues/89): сделать выбор
  Liquibase runner собственностью backend на trust boundary remote API.
- [#90](https://github.com/kimak-irmagi/sqlrs/issues/90): расширить
  `discover --vscode` рекомендациями extensions.
- [#91](https://github.com/kimak-irmagi/sqlrs/issues/91): углубить
  `discover --prepare-shaping` анализом input graph и alias layout.
- [#92](https://github.com/kimak-irmagi/sqlrs/issues/92): объяснять конкретные
  причины cache miss сверх `no_matching_state`.
- [#93](https://github.com/kimak-irmagi/sqlrs/issues/93): различать accepted
  asynchronous jobs и cancellation в provenance artifacts.
- [#94](https://github.com/kimak-irmagi/sqlrs/issues/94): добавить actionable
  guidance для регистрации и remote-profile errors в users/orgs CLI.

Дополнительными направлениями без отдельных issues остаются composite
ref-backed `prepare ... run`, parity run-side provenance/cache-explain и
zero-copy/cache-hit reuse. Hosted workflow expansion, Git mutation flow и более
широкие team/cloud repository features остаются отложенными за пределы
следующего local slice.

---

## Milestones

### M0. Архитектурный baseline

**Результат**: стабильные концепты и контракты до тяжелой реализации.

- Зафиксировать канонические сущности: project, instance, run, artefact, share
- Зафиксировать core API surface (create/prepare/run/remove + status/events)
- Принять подход к runtime изоляции для MVP (локальные контейнеры vs альтернативы)

**Статус**: сделано (архитектура закреплена ADR и локальным OpenAPI для engine).

**Завершённые baseline-документы**:

- [`sqlrs-engine.openapi.yaml`](api-guides/sqlrs-engine.openapi.yaml)
- [`local-deployment-architecture.RU.md`](architecture/local-deployment-architecture.RU.md)
- [`state-cache-design.RU.md`](architecture/state-cache-design.RU.md)

---

### M1. Local MVP (сценарий A1)

**Основной сценарий**: A1 локальная разработка с Liquibase.

**Целевые use cases**:

- UC-1 Поднять изолированный экземпляр БД
- UC-2 Применить миграции (Liquibase / SQL)
- UC-3 Запустить тесты / запросы / скрипты
- UC-4 Кэшировать и переиспользовать состояния БД

**Deliverables**:

- Taidon Engine + API (локальный режим) — **сделано** (локальный OpenAPI spec)
- Локальный runtime (контейнеры) с lifecycle экземпляра — **сделано**
- CLI (локальный): `sqlrs init`, `sqlrs config`, `sqlrs ls`, `sqlrs status`,
  `sqlrs plan:psql`, `sqlrs plan:lb`, `sqlrs prepare:psql`, `sqlrs prepare:lb`,
  `sqlrs run:psql`, `sqlrs run:pgbench`, `sqlrs rm` — **сделано**
- Cache v1 (prepare jobs + reuse state + retention) — **сделано (ядро)**
- Ограничения ёмкости кэша (лимиты размера + eviction) — **сделано**
  (core enforcement, CLI diagnostics, persisted size metadata, release
  cache-pressure coverage для локального профиля)
- Бэкенды snapshot ФС — **сделано** (заглушка overlayfs copy, Btrfs),
  **в планах** (ZFS)
- Liquibase адаптер (apply changelog) — **сделано (MVP scope)** (базовый
  локальный поток через `prepare:lb`/`plan:lb` реализован)
- Release happy-path e2e gate — **сделано** (покрытие Linux/macOS/Windows WSL
  для alias-driven сценариев Chinook, Sakila и Liquibase/JHipster, включая
  Btrfs в матрице валидации и отдельный local cache-pressure сценарий в
  release-проверках)
- Самодостаточное обнаружение движка в локальном релизе — **сделано** (native
  engine находится рядом с CLI или через `PATH`; Windows-архив также содержит
  совместимый Linux engine для WSL, атомарно устанавливает и восстанавливает
  его при повторном init)

**Опционально (nice-to-have)**:

- VS Code extension v0:
  - list instances
  - apply migrations
  - show logs and run results

**Exit criteria**:

- Cold start создает рабочий экземпляр
- Warm start переиспользует кэшированное состояние и значительно быстрее
- Миграции детерминированы и воспроизводимы

**Статус**: сделано (MVP baseline). Оставшийся публичный local follow-up теперь
в основном находится в M2 developer experience и в опциональных runtime
расширениях вроде ZFS.

---

### M2. Developer Experience (Post-MVP Local)

**Цель**: снизить трение при локальном onboarding и улучшить инструменты воспроизводимости.

**Целевые use cases**:

- UC-1, UC-2, UC-3 (с минимальной конфигурацией)

**Deliverables**:

- Project-tracked workflow aliases:
  - `*.prep.s9s.yaml` и `*.run.s9s.yaml`
  - явное cwd-relative alias-ref resolution для `plan`, `prepare` и `run`
  - alias-file-relative resolution для file-bearing paths, сохранённых внутри
    alias files
  - обычная композиция `prepare ... run` через raw и alias modes
  - явный alias inspection через `sqlrs alias ls/check`
  - явный alias creation через `sqlrs alias create`
- Advisory discovery tooling:
  - `sqlrs discover` с `--aliases`, `--gitignore`, `--vscode` и
    `--prepare-shaping`
  - copy-paste follow-up команды для создания alias, а также suggestions по
    исправлению `.gitignore` и `.vscode`
- Git-aware CLI (passive):
  - `diff` в path mode
  - bounded local `--ref` для `plan` / `prepare` / standalone `run` плюс
    ref-aware semantics в `diff` (`worktree|blob`)
  - provenance и cache explain
- VS Code extension v1 (optional):
  - one-click copy DSN
  - открыть SQL редактор (через существующие DB инструменты VS Code)

**Exit criteria**:

- Разработчик может выполнять типовые сценарии через явные repo-tracked recipes
  с низким локальным setup friction и понятной диагностикой происхождения/
  содержимого кэша.

**Статус**: сделано (public/local baseline). Alias execution, inspection,
authoring, generic advisory discovery, shared `internal/inputset` semantics,
`sqlrs diff`, bounded local `plan` / `prepare` / standalone `run` с `--ref` и
provenance/cache explain уже реализованы. Отслеживаемые implementation follow-up:
[#90](https://github.com/kimak-irmagi/sqlrs/issues/90),
[#91](https://github.com/kimak-irmagi/sqlrs/issues/91),
[#92](https://github.com/kimak-irmagi/sqlrs/issues/92) и
[#93](https://github.com/kimak-irmagi/sqlrs/issues/93). Более широкие ref-backed
composite-семантики, run-side diagnostics и zero-copy/cache-hit reuse остаются
за пределами принятого M2 baseline и пока не имеют отдельных issues.

---

### M3. Team On-Prem (сценарий A2)

**Основной сценарий**: общий Taidon для команды или подразделения.

**Целевые use cases**:

- UC-5 Интеграция с CI/CD
- UC-1..UC-4 в общем аутентифицированном deployment

**Deliverables**:

- Shared control-plane baseline для аутентифицированных multi-user deployment
- Remote users/orgs API contract и CLI client surface — **сделано
  (client/API contract slice)**; server-side persistence/provider
  implementation остается частью shared control-plane/auth baseline. Follow-up
  для CLI error guidance:
  [#94](https://github.com/kimak-irmagi/sqlrs/issues/94).
- Remote bootstrap и generic OIDC CLI auth — **сделано (CLI/OpenAPI slice)**;
  реализация server routes и gateway auth/tenant policy остаются частью shared
  control-plane/auth baseline ([izess#122](https://github.com/kimak-irmagi/izess/issues/122)).
- Remote source input sync — **сделано (client/API contract slice)** для remote
  prepare/plan/cache-explain retry и upload source blob-ов; server-side source
  resolution и storage implementation остаются частью shared control-plane
  baseline. Дефект remote Liquibase trust boundary:
  [#89](https://github.com/kimak-irmagi/sqlrs/issues/89).
- Team deployment gateway и service entrypoint baseline
- Shared state, artifact и audit handling с retention controls
- Базовый auth, tenant access, quotas и policy enforcement
- CI/CD integration templates и operator deployment path
- Baseline для team workflow compatibility и shared capacity scaling

**Exit criteria**:

- Несколько разработчиков могут параллельно запускать изолированные экземпляры
- Квоты предотвращают истощение ресурсов
- CI пайплайны стабильно поднимают и уничтожают экземпляры

---

### M4. Public Cloud Sharing (сценарий B3)

**Основной сценарий**: быстрые эксперименты и публичный шаринг.

**Целевые use cases**:

- UC-6 Делиться результатами экспериментов

**Deliverables**:

- Immutable run snapshots:
  - shareable bundles артефактов
  - redaction секретов
- Public read-only pages:
  - просмотр результатов
  - кнопка reproduce (clone в workspace пользователя)
- Anti-abuse controls:
  - rate limiting
  - лимиты экземпляров
  - enforcement TTL

**Exit criteria**:

- Пользователь может поделиться run ссылкой
- Другой пользователь может воспроизвести это в контролируемом окружении

---

### R1. Hosted Git Integration (опционально / research)

**Цель**: связать hosted/shared окружения с ревизиями репозитория, не делая
локальные открытые workflow зависимыми от hosted-инфраструктуры.

**Deliverables**:

- Git-backed project integration для hosted/shared environments
- Запуск или refresh workloads из выбранной ревизии репозитория
- Secure repository access и provenance-aware refresh flow

**Exit criteria**:

- Пользователь может привязать Git репозиторий и запустить экземпляр из выбранной
  ветки/коммита
- Обновления репозитория доступны в экземпляре без ручного ре-импорта

---

### R2. PR Automation (опционально / research)

**Цель**: автоматизировать warmup и diff workflow вокруг PR без раскрытия
credentials или runtime connection details.

**Deliverables**:

- Hosted automation path для PR-triggered warmup и diff workflows
- Integration surface для checks, callbacks или bot-driven review signals
- Reproducible PR summaries без раскрытия credentials или DSN
- Lifecycle hooks для refresh или retire подготовленного backend state

**Exit criteria**:

- PR label или slash command запускает warmup в контролируемом runner
- Check Run показывает summary diff/warmup без раскрытия секретов

---

### M5. Education (сценарии C4a/C4b)

**Основной сценарий**: задания, сдачи и оценивание.

**Целевые use cases**:

- UC-7 Подготовка заданий
- UC-8 Сдача и проверка результатов

**Deliverables**:

- Модель course/assignment/submission
- Autograding runner:
  - instructor-defined checks (SQL/tests)
  - структурированный отчет по оценке
- Instructor dashboard:
  - список сдач
  - сравнение результатов

**Exit criteria**:

- Преподаватель может опубликовать шаблон задания
- Студенты отправляют runs
- Преподаватель может оценивать консистентно

---

## Обоснование приоритизации

1. Local MVP (A1) дает немедленную продуктовую ценность и проверяет
   производительность ядра
2. Drop-in adoption снижает трение и ускоряет обратную связь
3. Team on-prem (A2) открывает enterprise-путь (квоты, auth, CI)
4. Sharing (B3) становится безопасным, когда есть артефакты, auth и квоты
5. Education (C4) естественно строится на sharing плюс role-based access

---

## Контроль области и решения, которые нужно зафиксировать рано

- DB engines для MVP (начать с одного, потом расширять)
- Механизм runtime-изоляции (container/k8s) и подход к snapshot
- Семантика кэша и правила инвалидации
- Границы безопасности (network egress, time limits, resource limits)
- Политика стабильности API (стратегия версионирования)

---

## Риски и смягчения

- Регрессии производительности из-за сильной изоляции
  - Смягчение: cache-first архитектура и benchmark gates
- Недетерминированные миграции и flaky states
  - Смягчение: строгий хэшинг, pinned images, воспроизводимые seeds
- Векторы абьюза в облаке (untrusted SQL)
  - Смягчение: сильная sandboxing, квоты, network policies, TTL

---

## Детализированные Архитектурные Документы

- [OpenAPI движка](api-guides/sqlrs-engine.openapi.yaml) (HTTP API +
  events)
- [`sql-runner-api.md`](architecture/sql-runner-api.RU.md) (timeouts, cancel,
  streaming, cache-aware planning)
- [`local-deployment-architecture.RU.md`](architecture/local-deployment-architecture.RU.md)
  и [`k8s-architecture.RU.md`](architecture/k8s-architecture.RU.md) (local + k8s)
- [`liquibase-integration.md`](architecture/liquibase-integration.RU.md) (modes,
  config discovery)
- [`state-cache-design.md`](architecture/state-cache-design.RU.md) (snapshotting,
  hashing, retention)
- [`cli-contract.RU.md`](architecture/cli-contract.RU.md) (commands and exit codes)
- [`runtime-snapshotting.md`](architecture/runtime-snapshotting.RU.md) (details
  of the snapshot mechanics)

Без отдельного GitHub issue остаётся незавершённым сводный security model для
cloud hardening, redaction и audit.

- [`git-aware-passive.md`](architecture/git-aware-passive.RU.md) (CLI by ref,
  zero-copy, provenance)
- [`git-aware-active.md`](architecture/git-aware-active.RU.md) (PR automation,
  warmup/diff checks)
- [`k8s-architecture.md`](architecture/k8s-architecture.RU.md) (single entry
  gateway in k8s)
