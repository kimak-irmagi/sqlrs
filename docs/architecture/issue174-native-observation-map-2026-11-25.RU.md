# #174: native-наблюдения NW05/NW06

Статус: все пять обязательных Linux native controls прошли на точном source
`continuation-v7` из 763 файлов без skipped/failed tests. Перечисленные ниже
реализованные наблюдения NW05/NW06 получили свежие native-доказательства в этой
точке. Это не общая R01-приёмка; последующие изменения source требуют новой
итоговой квалификации. Unit observer не заменяет эти Docker-доказательства.

Утверждённая W04-программа переиспользует пять настоящих Docker controls. Старые
тесты и assertions не меняются. Native fixture создаёт production PrepareService
с native ManagedAccess, реальным SQLite/access ownership, copy StateFS,
PostgreSQL и stock Liquibase; явный native opt-in не должен превращать отсутствие
prerequisite в успешный skip.

| Утверждённое наблюдение | Существующее native-доказательство | Дополнительные default-проверки |
| --- | --- | --- |
| NW05 retained planning DB admission/readiness, точный clone/DB tuple без замены | `TestPlanningDBHandoffDocker`: до первого SQL одна фактическая DB allocation, generation/runtime/source/path/physical identity, readiness row и retired private planner capture; каждый child и published instance используют ту же DB | Connected workflow, complete worker-port matrix и первоначальные startup refusals |
| NW05 свежая working DB после cached prefix | `TestPlanningDBHandoffDocker` и `TestMainPathLiquibasePrepareDocker`: публичное удаление final-state/instance сохраняет реальные prefixes; тот же recipe исполняет только SQL3. Handoff control считает две реальные allocation (preview и свежая working DB), запрещает использовать пустую preview, проверяет disposed preview ownership и реальные rows | FreshWorkflowReachedRefusals и helper/credential/session journal refusal matrices |
| NW06 stopped DB resume, успешный child, managed proof, snapshot/quiescence и дальнейший SQL | Production native path выполняет три changes через один runner/DB; каждый retained prefix независимо восстанавливается и проверяется SQL; проверяются реальные final rows и migration counts. Native ManagedAccess проверяет свежие подключения/identity в настоящем пути | NormalStepOutcomeBoundary, connected access/DBMS/journal cuts и SnapshotPublicationAuthority |
| NW06 known nonzero result, обычный failure и принятая cancellation сохраняют точное ownership и выполняют cleanup до fallback | `TestMainPathLiquibaseKnownFailureDocker`, `TestMainPathLiquibaseCancellationDocker`, `TestStepResultMainPathNativeDocker`: реальные child/SQL/capture outcomes, точные journal transitions и фактическое удаление контейнеров/файлов | Alternate worker-port matrix, selected failure/cancellation lifecycle и retained-planning cancellation |
| Полная успешная publication и cleanup | Main-path/handoff controls проверяют реальную result DB identity, SQL contents, независимое точное отсутствие временных allocation до fixture fallback, освобождение capture slots и публичное удаление | Прежние working-instance handoff/finalization inventories; Native/default profiles не объединяются |

Read-only prerequisites сохранены в
`coverage/issue174-native-prerequisites-20261125-v1.json`. JDBC artifact —
42.7.13, SHA-256
`6e0e4cc2d8cae902084f8a2b18728b073a6fd9d1f87c9d8bff8f298c18185b93`.
Сохранены локальные PostgreSQL/Liquibase image IDs, repository digests, OS и
architecture; сами по себе они не доказывают успешный прогон.

`coverage/run-required-native-qualification-20261125.py` оборачивает команду
квалификации точного source и требует все пять native roots, отсутствие skipped/
failed tests, проверку source до/после и неизменность JDBC bytes. Raw Go exit
хранится отдельно от qualification. Native profiles не входят в portable
coverage. Квитанция
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-linux-native-liquibase-continuation-v7.native-qualification.json`
получила qualified: все пять roots прошли, source проверен до/после, JDBC bytes
и image inputs не изменились. Сопутствующие `.prerequisites.json`, `.command.json`,
`.jsonl`, `.exit` и `.verification.json` сохраняют provenance. RF discharged/closed
histories — отдельные наблюдения; эти пять normal-path controls их не закрывают.
Оставшиеся module/package и CLI gates приведены в
[полной контрольной точке](issue174-engine-checkpoint-results-2026-11-25.RU.md).
