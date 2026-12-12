# #174: квалификация combined v15, 30 ноября

Статус: полные Windows/Linux engine-повторы прошли. Первый native Liquibase
прогон отказал по timeout registry token. Оставшаяся квалификация и свежие CLI
результаты — в [результатах 4 декабря](issue174-qualification-results-2026-12-04.RU.md).
Приёмка #174 остаётся открытой.

## Исходники и успешные ограниченные проверки

[Результаты 29 ноября](issue174-approved-removals-results-2026-11-29.RU.md)
фиксируют утверждённые удаления и интеграцию без изменения байтов T/J/P metadata
families и SB01–SB02. Все 791 Go/module inputs и 45 supporting inputs сохраняют
`coverage/programme-2026-11-29-combined-v15-build-sources.json`, SHA-256
`6f79900c20e42226b3475dd1974d11788ebb0469f7da3fbc7af9efce104c420b`.
Полный Linux snapshot overlay прошёл: 88 pass, один существующий skip.
Это проверка границы команды, а не native Btrfs qualification.

## Первый combined Windows-прогон не квалифицирован

Первая полная Windows v15 попытка содержит 2827 успешных test events, восемь
skip и отказ пакета prepare. На
`TestIssue174NormalSessionStartup/publication` Go сообщил
`Test killed: ran too long (33m0s)`; package elapsed составил 32184,861 секунды.
Windows Kernel-Power подтверждает сон/возобновление во время кампании. События:
`coverage/issue174-host-power-events-20261130.json`. Это поддерживает диагноз
внешнего прерывания; продуктовый дефект отсюда не следует, а частичный профиль
не становится полным результатом модуля или пакета.

После обнаружения отказа остановлено только проверенное дерево собственного Go
процесса. Квитанция: `coverage/issue174-v15-windows-failure-stop-20261130.json`.
Исходный префикс `issue174-combined-2026-11-29-windows-engine-v15` сохраняет
JSONL, stderr, exit 4294967295, частичный профиль и успешную проверку исходников
до/после. Последовательный controller остановился; Linux/native/race не засчитаны.

Точный прерванный subcase затем прошёл за 0,52 секунды на тех же v15 исходниках,
без skip и изменения проверок. Квитанция в engine coverage:
`issue174-startup-reproduction-2026-11-30-windows-v15.verification.json`.
Это воспроизведение, а не замена полного прогона.

## Условия повтора

Полный Windows-повтор прошёл: 11519 успешных test events, 57 skip, ошибок нет;
module 16784/17552 (95,6244%). Каждый пакет достиг 95%.
Prepare — 5533/5823 (95,0197%), queue — 3963/4167 (95,1044%), command —
375/394 (95,1777%), snapshot — 93/96 (96,875%). Точный независимый отчёт:
`coverage/issue174-combined-controls-20261130-windows.json`.
Это фактические итоги полной команды, без объединения с overlays или v13.

Новые команды используют
`issue174-combined-2026-11-30-{windows|linux}-{mode}-v15-r1` в engine coverage.
Снимок исходников, Go 1.25.5, standard caches, serial packages, count=1,
полный лимит 30m на пакет и cross-package instrumentation сохранены.
Default, native и targeted race команды независимы. Native wrappers требуют
точных корневых тестов, нулевых skip и стабильных image/JDBC inputs.
Старые/новые профили и профили разных ОС не объединяются.

Windows launcher запрашивает `ES_CONTINUOUS|ES_SYSTEM_REQUIRED` через
`SetThreadExecutionState` для своего потока на время последовательной кампании.
В `finally` восстанавливается прежнее состояние. Запрос и восстановление:
`coverage/issue174-combined-retry-serial-status-20261130.json`.
Это условие выполнения, без продуктовых изменений и изменения списка тестов.

После завершения команд отчёт должен независимо проверить модуль и каждый
затронутый пакет на 95%, сохранить точные skip и hashes сырых данных и отдельно
квалифицировать обязательные native/race проверки. CLI CN05.1/#173 и корректные
RF transferred/released/closed positive histories открыты. Завершение roadmap
и готовый PR не заявляются.

Отдельно проверена идентичность CLI inputs: все 556 CLI/runtime/support inputs
совпадают с сохранённым manifest 25 ноября, включая workspace-файл. Квитанция:
`coverage/issue174-cli-input-identity-20261130.json`. Это не новый CLI-прогон
и не превращает известный отказ CN05.1/#173 в успешную квалификацию.

Свежие полные Windows/Linux CLI-команды поставлены после engine/native/race
controller. Их отдельный manifest: `coverage/cli-2026-11-30-v2-build-sources.json`,
556 inputs, SHA-256
`ed897d2648f46df74acf76bebb5ae8db69a841a7730ef9a036570f6978de51e9`.
Сохранён весь утверждённый test inventory, включая CN05.1. Любой ненулевой
результат остаётся отказом команды, даже если все failures относятся к #173.
