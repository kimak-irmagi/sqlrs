# #174: аудит замкнутых DTO и безошибочного parser flush

Статус на 2026-11-29: DT01–DT05 и FL01–FL02 утверждены и применены; см.
[решение](../adr/2026-11-29-issue174-bounded-dead-code-removals.md).
Manifest кандидата и overlay-квитанции ниже — исторические данные до согласования.
Это отдельная область от 47 statements reconciler и трёх удалений S01.
Новая квалификация выполняется на фактически изменённых исходниках.

Программа покрытия требует связать непокрытые statements с требованиями.
Следующие семь error-ветвей не имеют входа, способного вернуть ошибку при нынешних
конкретных типах и локальном control flow. Доказательство — аудит типов и вызовов,
а не нулевое покрытие.

| Кандидат | Нынешняя операция | Доказательство и ограниченная замена |
| --- | --- | --- |
| DT01 | `submitObservedForPurpose`: Marshal `Request` | Только строки, bool, срезы строк, map string→string и указатель на строку. Удалить невозможную error-ветвь; сохранить encoding и admission. |
| DT02 | `updateTaskStatus`: Marshal `*ErrorResponse` | Только три строковых поля. Сохранить точные error bytes задачи и реальные ошибки queue. |
| DT03 | `succeed`: Marshal `Result` | Только шесть строковых полей. Сохранить очистку managed DSN, encoding, persistent/event операции. |
| DT04 | `failJob`: Marshal `*ErrorResponse` | Тот же замкнутый DTO, что DT02. Сохранить failed status, исходные terminal data и события. |
| DT05 | `admitContainerLiquibase`: Marshal `persistedContainerRequest` | Встроенный Request и указатель на containerAdmissionSnapshot, содержащий строковые срезы и строку. Сохранить snapshot и admission/confirmation protocol. |
| FL01–FL02 | `parseLiquibaseUpdateSQL`: два вызова локального `flush` | Все return возвращают nil. Сделать closure без результата и вызывать напрямую; сохранить порядок changesets, SQL bytes/hashes и настоящую validation error внешнего parser. |

В этих графах нет interface, floating point, function/channel, рекурсивных ссылок,
неподдерживаемых map keys или пользовательских JSON/Text marshalers. Аудит пакета
не нашёл MarshalJSON/MarshalText у этих DTO. Nil pointers и неверный UTF-8 не
создают возвращаемую Marshal error для этих типов. Resource panic не является
возвращаемой ошибкой и не переклассифицируется. При будущем изменении типов DTO
контракт нужно проверить снова; комментарии кандидата ссылаются сюда.

Это доказательство нельзя переносить на map с `any`, внешний RawMessage,
finalizationcodec validation, произвольные error types, filesystem/driver errors
и другие ветви. `capacityError`, нынешние success guards appendEvent и все прочие
условия остаются. Parser по-прежнему возвращает реальную missing changeset error.
Старые тесты не меняются и не удаляются.

Точный кандидат: `coverage/issue174-closed-dto-removal-candidate.patch`;
хеши исходников/замен и пути трёх замен:
`coverage/issue174-closed-dto-removal-candidate.json`. Меняются только manager.go,
liquibase_container_binding.go и liquibase.go. Все сигнатуры вне локальной flush
closure, native capabilities, схемы, CLI и API сохранены.

Альтернативы — оставить честное нулевое покрытие либо вводить искусственные
serializer failures для DTO, не способных их породить. Последнее создаёт seam
без product requirement. Предлагаемое ограниченное удаление следует подходу S01,
но прежнее утверждение распространяется только на три названные там ветви.

Кандидат собран через overlays с публичным connected workflow, отказами записи
owned marker/capacity, cold/fresh entropy matrix и полными argument/checksum
проверками: по 34 pass на обеих ОС, без failures/skips. Receipts:
`backend/local-engine-go/coverage/issue174-closed-dto-candidate-2026-11-26-{windows|linux}-qualified-overlay-v1.*`.
Это проверки кандидата, а не новый полный/native qualification или процент
приёмки. Профили разных команд не объединяются. Ревью не выявило известных
P0–P2 в этом точном ограниченном предложении.

Корневой AGENTS.md §6 требует утверждения плана удаления. Аудит подготовлен для
такого решения: ни owned-artifact approval, ни ответ о другом удалении reconciler
на 47 statements не разрешают эти семь удалений.
