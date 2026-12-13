# #174: граница IO собственных артефактов

Статус: утверждено пользователем 2026-11-25, Asia/Bangkok: «Утверждаю границу, sync и OA01–OA07».
Разрешены реализация границы и directory sync при marked reopen; прежнее
S01-разрешение трёх провайдеров сохраняется в своей области.

## Основание и область

Полная Windows-команда `continuation-v6`: 9116 успешных событий, 57 пропусков,
16409/17567 statements (93,4081%). Проверенный source содержит 756 Go/module
файлов. Ещё семь новых групп прошли по 114 событий на каждой ОС; интегрированный
source из 763 файлов проходит полную квалификацию. Выбранные профили не
прибавляются к полному проценту; прирост покрытия здесь не обещается.

Существующие порты уже проверяют helper CAS publication/read/materialization,
реальную потерю credential, SQLite seal ABORT, отказы StateFS и настоящую Windows
sharing denial. Остаются требования к соседним операциям ownership marker:
write, file sync, close, platform publication, directory sync; полному осмотру
namespace, точному удалению, Close защищённых settings и локальным state markers.
FileOps сейчас доступен только трём провайдерам. Отказ целого runtime или SQLite
останавливает выполнение раньше нужной отдельной границы owner.

Меняются только выбор локальной файловой зависимости и подтверждение durability
при обычном повторном открытии ownership marker. Нет новых CLI/API/configuration
настроек, схемы, dispatcher, native verifier или trusted producer. Владельцы CAS,
DB authority, job/state gates, runtime mounts и PostgreSQL файлов сохраняются.
Удаление неиспользуемого capture helper остаётся отдельным
[предложением](issue174-capture-reconciler-audit-2026-11-25.RU.md), а не принятой мерой.

## Внутренняя структура и владение данными

`internal/prepare/fileops.Ops` и Native остаются неизменными. В prepare добавляется
закрытое значение `ownedArtifactIO`: ссылка Ops и закрытая projection-marker facet:

```go
type projectionPendingFile interface {
    Write([]byte) (int, error)
    Sync() error
    Close() error
}
type projectionMarkerIO interface {
    CreatePending(path string) (projectionPendingFile, error)
    PublishOwner(pending, owner string) error
    SyncDirectory(path string) error
}
```

Native использует прежние `O_WRONLY|O_CREATE|O_EXCL`, mode 0600 и действующие
OS-specific `publishProjectionOwner`/`syncProjectionDirectory`. Сохраняется
publication-поведение POSIX/Windows; generic rename его не заменяет. Facet не
владеет namespace, metadata, секретом или environment state.

PrepareService один раз выбирает и фиксирует пару до первой операции с собственным
локальным артефактом. Nil выбирает Native. Публичного изменяемого setter нет.
Тесты owning package могут передать закрытую пару до первого использования.
`liquibaseProjectionOwner`, job/copy handles и cleanup closures сохраняют точную
выбранную пару; другой service или последующая configuration не меняют capability
старого handle. Выбор/cache выполняется под существующим projection mutex;
SQLite и файловые операции под этим mutex не выполняются.

`localLiquibaseProjectionOwner` разделяется соответственно: под mutex выбрать/
зафиксировать пару, проверить строку root и выбрать/cache чистое owner-значение;
отпустить mutex до любого осмотра/создания namespace. Каждый caller, включая
cached-owner caller, проверяет выбранный root вне mutex до возврата пригодного
handle. Concurrent first selection выбирает одну пару. Неудачная validation не
даёт allocated job/copy; заблокированный IO одного job не удерживает общий
selection mutex. Cached metadata не доказывает текущую корректность файловой
системы.

Projection traversal, создание каталогов, чтение marker и удаление собственных
файлов используют Ops. Чистые вычисления путей, ownership predicates, native
reparse checks и генерация криптографических identity остаются вне границы.
Caller по-прежнему проверяет всё поддерево до удаления. Platform preparation
read-only файла передаёт chmod в тот же Ops после прежнего native predicate.

Удаление worker helper files и запись локального state-build marker
используют тот же Ops через закрытые helpers. Создание helper через materialization
остаётся ответственностью inputbundle Store с его собственной capability, как и
существующие CAS publication/read/materialization; service IO её не заменяет. Старые сигнатуры helpers сохраняют
Native wrappers. PGDATA/runtime операции и StateFS через эту capability не
перенаправляются. Уже созданные inputbundle/driverbundle Store сохраняют свои
capabilities; скрыто переопределять их нельзя.

В effectiveconfig добавляется factory внутреннего пакета, создаваемая со ссылкой
Ops. Её методы CreateProtected/CreatePlannedProtected/OpenPlannedProtected вызывают
прежние закрытые Ops-aware реализации. Старые функции пакета сохраняют сигнатуры
и Native defaults. Owned configuration calls PrepareService выбирают эту factory;
возвращённый ProtectedConfig сохраняет Ops до Close. Это передаёт уже утверждённую
capability провайдера доверенному owner без изменения формата, путей или secrets.

Выбор и handles находятся только в памяти. Durable admission/cleanup authority
по-прежнему принадлежит SQLite; owner.json — только locator guard. Capability не
сериализуется и не берётся из запроса, environment flag или клиентского файла.

## Взаимодействие и durability

1. Выбрать неизменяемую пару capabilities; взять прежний keyed job gate.
2. Проверить SQLite allocation authority; проверить/создать confined namespace
   через Ops с прежними link/reparse и complete-subtree checks.
3. Для нового marker эксклюзивно создать owner.pending, записать прежний точный
   DTO, синхронизировать и закрыть файл. Ошибка не даёт job/copy authority;
   точный inspectable namespace остаётся доступным прежнему retry/cleanup пути.
4. Выполнить прежний platform publish и успешно синхронизировать каталог до
   возврата пригодного allocation handle.
5. Для уже marked namespace повторно проверить точный marker и текущую SQLite
   authority, затем синхронизировать каталог перед возвратом handle. Это явная
   ограниченная поправка: retry после неуспешного directory sync не принимает
   просто видимые байты за подтверждённое durable ownership. Marker не
   переписывается; SQL/native business operation не повторяется.
6. Создавать payload только после успешной ownership-границы. Частичный отказ
   возвращает прежний partial-copy handle, только если copy действительно создана.
7. Cleanup проверяет SQLite authority и весь namespace до traversal. Ошибка
   удаления сохраняет точный locator; повторный вызов проверяет остаток и удаляет
   только своего owner. Старые handles сохраняют первоначальный Ops.

Нового общего retry/reconciliation механизма нет. Неизвестный исход publication
или sync означает ошибку данного вызова; последующий явный OpenJob устанавливает
свою полную границу. Native Windows synchronization сохраняет действующий
write-through publication контракт, включая directory-sync no-op.

## Утверждённые семейства тестов

Перед fault fixture выполняется полный реальный native control. Все операции
передаются настоящей реализации, кроме одного достигнутого отказа или явно
зафиксированного lost reply после реального эффекта. Даже отказавший Close
закрывает настоящий handle ровно один раз. Нельзя подделывать успешное filesystem/
native absence, FileInfo, отключать guards, создавать невозможные пути/entropy
failure или менять assertions старых тестов.

| ID | Конечная матрица и требуемое наблюдение |
| --- | --- |
| OA01 | Native defaults и явный выбор для двух service/owner, concurrent first selection, job/copy handles и cleanup closures; blocked IO не удерживает selection mutex, неудачная validation не даёт allocated handle, cached owner снова проверяет namespace; первоначальная capability сохраняется при независимых операциях; nil выбирает Native, клиент не может задать capability. |
| OA02 | Exclusive marker create, реальная write/sync/close, platform publication и directory sync: отказ перед каждым достигнутым эффектом, lost reply после реальной publication/sync, сохранение точных pending/owner bytes, ошибка не даёт handle; явный reopen проверяет namespace и завершает directory sync без перезаписи marker. |
| OA03 | Отказы confined ancestor/job/copies/payload creation и Lstat на каждой достигнутой операции; collision не даёт владеть старой copy; частичная allocation сохраняет точный новый locator. |
| OA04 | Отказы marker read, полного job/copy enumeration, WalkDir и per-entry inspection; до полной валидации нет удаления; старые marker/payload/sibling inventories сохранены. |
| OA05 | Отказы read-only preparation и payload/copy/job removal на каждой достигнутой границе; partial locator сохраняется, продолжение удаляет только нужного owner и сохраняет другую copy/CAS; поздний Close идемпотентен. |
| OA06 | Effectiveconfig factory передаёт выбранный Ops через creation/open/Close. Связанные planning/session/publication/cleanup consumers останавливаются на достигнутых settings IO отказах, сохраняют защищённый locator, не раскрывают и не регенерируют credentials. Переиспользовать S01 provider controls без дублирования grammar tests. |
| OA07 | Отказы helper cleanup и локального state-build marker через существующие worker/psql/StateFS histories; соответствующая безопасная nonterminal/terminal классификация, нет дальнейшей publication, SQL replay или replacement DB. Native/default квалификация раздельна, старые assertions сохранены. |

## Ревью и граница программы

Проверены lifetime dependencies и mutex, полная ownership validation, partial
handles, настоящий Close, OS publication semantics, secrets, изоляция CAS и
отсутствие sync confirmation при reopen. Черновик исправлен: старые handles
удерживают первоначальную capability; сохраняется platform publication helper;
directory sync явно требуется и на marked reopen. Известных P0–P2 design-проблем
в предложении не осталось. Пользователь утвердил реализацию; результаты квалификации фиксируются отдельно.

Во втором ревью дополнительно проверен текущий объединённый cache/IO-блок в
`localLiquibaseProjectionOwner`. Описанный двухфазный выбор явно задаёт lock
ordering и исключает вложенный selector lock и выдачу непроверенного cached
namespace. Прежний ADR трёх провайдеров сохраняет силу; расширение его не отменяет.

После полученного согласования сверить architecture/README, построить утверждённые тесты до
product code, затем выполнить полные affected packages и общую квалификацию
программы на границе work package. Пересчитать per-line остаток и неизменные
module/affected-package пороги. Расширение не закрывает независимый queue backlog,
RF discharged/closed native histories и CN05.1/#173. Уже утверждённую независимую
работу продолжать без согласований микропартий.


Решение пользователя разрешает реализацию описанных flow/structure и OA01–OA07.
Удаление unused reconciler не входит в это решение и остаётся отдельным предложением.


Реализация и квалифицированная контрольная точка: [результаты 26 ноября](issue174-owned-artifact-results-2026-11-26.RU.md). Утверждённая граница реализована; общая программа покрытия остаётся открытой.
