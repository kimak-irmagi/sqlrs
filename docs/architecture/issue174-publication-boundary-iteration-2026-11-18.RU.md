# #174: проект проверок отказов публикации и отсутствия planning artifacts

> Отклонён пользователем 2026-11-18; не реализовывать отдельной итерацией.
> Для планирования заменён [полной программой покрытия](issue174-coverage-program-2026-11-18.RU.md).

Статус: отклонён; не реализован. Корневой AGENTS.md §§2/6 требует
согласования нового списка тестов и итерации покрытия. Изменения старых тестов,
product seam, схема, протокол и recovery dispatcher не предлагаются.

## Проверка требований

Перед согласованием использовать итоговый [PF-отчёт](issue174-published-failure-evidence-2026-11-18.json)
для ранжирования непокрытых строк. Цель — существующие publication consumers
normal worker и adapter отсутствия planning artifacts.
[Working handoff design](issue89-working-instance-handoff-design.md) требует
точного владения runtime при публикации и private cleanup.
[Normal storage boundary](issue89-normal-path-storage-extraction.md) сохраняет
обычные planner, cache-result publication и failure consumers. Эти ветви имеют
действующие требования и не предлагаются к удалению как мёртвый код.

Существующий API требует точных executor ID/name и protected-input reference
перед наблюдением отсутствия. Существующий protected file нельзя считать
отсутствующим. Working publication останавливается при отказах task/runner/session/
restart/native proof до activation, выделения replacement DB, SQL, transfer или
cleanup. Cache publication аналогично останавливается при отказе task/start.
Требования уже документированы; новое продуктовое поведение не предлагается.

## Итоговый предлагаемый список тестов

| ID / тест | Сценарии и обязательные наблюдения |
| --- | --- |
| NW10 — `TestIssue174PlanningArtifactAbsenceAuthority` | Через существующий normal absence adapter принимаются только сохранённые executor ID/name либо точный protected-input reference. Ошибка/cancellation executor absence и исходный context передаются один раз. Реальные собственные временные файлы: существующий input запрещает подтверждение, удалённый разрешает; чужие ID/reference/kind отклоняются до runtime observation, посторонние файлы сохраняются. Это метаданные/порядок и filesystem absence, без native executor proof. |
| NW11 — `TestIssue174WorkingPublicationRefusalBoundary` | Существующий working-publication consumer с текущими owned session/access fixtures и наблюдающими queue/runtime adapters. Отказы prepare-instance status, runner-stop, чтения/отсутствия session/чужого cursor, DB restart intent, resume и реальной managed verification. Для каждой границы есть достигающий её контроль; отказ блокирует последующие вызовы. Сохраняются durable job/session/clone/publication locators, owned helper/config и published state; нет replacement DB, SQL, instance activation, transfer, disposal или terminal success. Успешные native verification/activation не фабрикуются. |
| NW12 — `TestIssue174CachePublicationRefusalBoundary` | Существующая cache-result publication с реальным owned published state/access marker. Отказ prepare-instance status до allocation; достижение отказа реального runtime start/managed verification с точным state/planned operation. Безопасная ошибка, сохранение durable locators; нет host SQL fallback, instance activation, finalization или cleanup. Проверить выбор cache/working consumer существующим result selector до достижимого отказа. Успешные native start/password/publication остаются вне итерации. |

Перед реализацией проверить существующие normal-worker, managed-publication,
planning и handoff тесты на противоречия. Использовать текущие интерфейсы и
реальные owned inputs; doubles подтверждают только достигнутые consumer boundaries.
Не фабриковать trusted markers, native proof, terminal intent или успешную
activation. Native-success NW05/NW06 остаются явно открытыми. Если обязательному
случаю нужен новый seam/protocol/native fixture — остановить его для отдельного
проектирования, не подменять успешное доказательство.

Проверка проекта не выявила P0–P2: пределы наблюдений, положительные контроли,
ограниченный охват существующих consumers и native stop clause указаны явно.
После согласования выполнить полные prepare/queue на обеих ОС с фиксированными
хешами, raw events и построчными профилями. Ранжировать независимо; ниже 95%
запросить следующую итерацию. Не объединять ОС/профили и не выводить whole-engine
покрытие. Прежние CLI/#173, Linux app и idle/native gates остаются открытыми.

Итоговый PF-рейтинг на обеих ОС подтверждает первое место worker: **446 zero-hit block-intersected строк / 330 непокрытых statements**; disposal второй: **418 / 185**, finalization третий: **402 / 191**. Каждая новая группа проверяет достижимые требования первого файла.
