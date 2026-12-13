# #174: нынешний полный CLI regression refresh

Статус: обе полные команды завершились с сохранённым отказом CN05.1/#173.
Это диагностика покрытия красных команд, не green CLI acceptance.

| Полная default CLI-команда | Pass | Fail events | Skip | Covered / total |
| --- | ---: | ---: | ---: | ---: |
| Windows | 2922 | 5 | 21 | 12119/12583 = 96,3125% |
| Linux | 2966 | 5 | 38 | 12222/12792 = 95,5441% |

Каждая команда использует `go test ./... -p=1 -count=1 -timeout=10m -coverpkg ./...`
с отдельными JSON, stderr, exit и coverage-файлами. На обеих платформах записан
Go 1.25.5. Профили и знаменатели платформ остаются отдельными; объединение
engine/CLI и разных команд не засчитывается. Оба exit codes — **1**.

Падают только четыре leaf cases `TestIssue89CNLiquibaseBlobArtifacts`:
`--searchPath` и `--search-path`, каждый со split и equals defaults arguments.
Пятое failed test event — их родитель, а не другая регрессия. Package-level
failure events к числу тестов не добавляются. Все остальные выполненные тесты
проходят. Утверждённое поведение search roots ещё противоречит отказу в main;
прежнее решение пользователя сохраняет оба требования и зависимость CN05.1 от
#173. Проверки, selectors, skip policy и продуктовая семантика search path
для сокрытия этого результата не менялись.

Совпадающий снимок — `coverage/cli-2026-11-25-v1-build-sources.json`, SHA-256
`1d5f69d1e545c5a969dd1de4824e7b547fcf7cae7cfa2f84b027e892a330e8de`.
Он сохраняет 556 source/data/workspace inputs и их точные байты в соответствующем
каталоге `-build-inputs/`. Его 525 CLI/runtime-go Go/module-файлов побайтово
совпадают с M01: добавлений, изменений и удалений нет. Runner проверяет полный
inventory до и после каждой команды; пути Go cache не меняются.

Префиксы raw-команд —
`frontend/cli-go/coverage/issue174-programme-2026-11-25-{windows,linux}-cli-v1`.
Каждый `.summary.json` содержит отдельные per-file uncovered blocks, координаты
строк и имена отказавших тестов. Raw JSON сохраняет все skipped cases.
Default skipped native/init/btrfs checks не получают native acceptance credit.
Связанный JSON report содержит эти списки случаев и source provenance.

Числовой минимум превышен в этих красных profiles. Green CLI acceptance остаётся
зависимым от #173 и применимых native gates; проценты не объявляются завершением.
Независимая engine quality work продолжается по утверждённой конечной программе.
