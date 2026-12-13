# #174: контрольная точка продолжения consumer-проверок

Статус: только квалификация выбранных тестов. Эта точка не заменяет полные
[замеры lifecycle](issue174-lifecycle-results-2026-11-25.RU.md).

В рамках утверждённой конечной программы к набору из 748 файлов добавлены шесть
тестовых файлов:

| Группа | Проверяемое требование | Успешные события development на Windows |
| --- | --- | ---: |
| Disposal observations | Противоречия active cache-selection/nonstart/unknown-discard и связей failure owner не дают полномочий; полный независимый inventory сохраняется | 23 |
| Managed host credentials | Planning/execution получают точный приватный credential отдельно от публичных аргументов и диагностики; реальная потеря файла останавливает исполнение без регенерации | 5 |
| Binding transactions | Реальные admission, embedded/mounted execution binding и первый/повторный step binding; каждый достигнутый отказ чтения/stream/SQLite READONLY откатывается, сохраняя чужие строки и sequences | 44 |
| Retained defaults | Неявный и явный split/equals файл читается из исходного CAS после клиентской правки; отсутствующий явный файл, каталог и повреждённое содержимое не дают частичных settings | 8 |
| Binding ports | Fresh/saved binding останавливается при нечитаемых prerequisites, отказе resolution или противоречиях image/config без изменения journal и без пригодных полномочий в результате | 15 |
| Cancellation UTC | Публичный writer сохраняет принятые UTC/nanosecond/zero-offset байты; неверная лексика/календарь дают нулевые полномочия и не меняют строки | 18 |

Шесть файлов перенесены побайтово из успешных неизменяемых development inputs.
Квитанция переноса:
`coverage/issue174-programme-2026-11-25-six-consumers-integration.json`.
Проверка source delta подтверждает шесть новых тестов без изменения или удаления
прежних Go/module файлов. Неудачные черновые прогоны сохранены как диагностика и
не засчитываются в квалификацию. Прежние assertions, product capabilities и
ограничения схемы для этой точки не менялись.

Точный source snapshot:
`coverage/programme-2026-11-25-continuation-v5-build-sources.json`, 754 Go/module
файла, SHA-256
`7529cce8beb08f48ac035f87cce60c553cbb466d76526cfa3472a8ab7182494a`.
Рядом сохранены соответствующие неизменяемые build inputs и квитанция source delta.

`coverage/run-consumer-focus-20261125.py` совместно квалифицирует шесть групп и
существующие native Windows projection IO тесты: Go 1.25.5, последовательное
исполнение пакетов и проверка sources до и после каждой команды:

| ОС | Успешные события | Отказы | Область |
| --- | ---: | ---: | --- |
| Windows | 129 | 0 | Шесть групп и Windows-only sharing-denial тесты |
| Linux | 113 | 0 | Шесть групп; Windows-файл исключён суффиксом ОС |

Обе команды используют два затронутых пакета, `-count=1`, `-timeout=15m` и
сохранённый точный selector. Префиксы:
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-{windows,linux}-consumer-focus-v5`.
Это доказательства выбранных тестов, а не проценты всего engine. Их hits не
объединяются с прежними командами или между ОС.

Реальные Windows sharing-denial случаи доказывают отказ файловой системы и
успешную очистку после разблокировки. ManagedAccess и metadata observers остаются
явно ограниченными consumer-фикстурами: успешная native-аутентификация, физическое
отсутствие, discharged RF history и будущий recovery producer не подделываются.

Общая приёмка остаётся открытой: последние полные engine-команды измерили
92,5941% Windows / 92,6572% Linux на прежнем наборе из 743 файлов. Native
NW05/NW06 и RF discharged/closed histories требуют собственных доказательств.
CLI CN05.1 остаётся зависимым от #173 с сохранением обоих утверждённых требований.
Отдельное предложение удалить неиспользуемый capture helper ожидает решения
пользователя; эта точка его не удаляет и не предполагает разрешения.
