# client

## Сертификат устройства для М11

Для проверки сертификата на Windows или Linux задайте службе Client переменную
`ENDLESSNET_CLIENT_POSTURE_IDENTITY_<ID>`. Подставьте ID регистрации в верхнем
регистре без дефисов. Значение — абсолютный путь к PEM-файлу, содержащему
сертификат устройства, промежуточные сертификаты и соответствующий закрытый ключ.
Предоставьте доступ к файлу учётной записи службы. На Linux Client принимает файл
только с отключёнными правами группы и остальных пользователей, например `0600`.

Когда правило для этого узла требует сертификат, Coordinator выдаёт случайный
одноразовый запрос. В следующем объявлении Client передаёт цепочку сертификатов и
подпись объявления. Если файл недоступен, проверка сертификата даёт «неизвестно».

## Windows без UI

Установите standalone MSI на Windows11 x64 и выполните `endlessnet up`.
Консоль покажет HTTPS-ссылку EndlessNet: подтвердите вход и добавление компьютера
в браузере, в том числе на другом устройстве. Сервер назначает личный Account и
дефолтную сеть; CLI не просит выбирать сеть. Успех подтверждается только фактическим
Connected либо LOCAL_READY для единственного устройства без peers; LOCAL_READY
не подтверждает peer traffic. `endlessnet status` показывает этап, `endlessnet down` отключает туннель
без удаления регистрации; закрытие консоли не останавливает службу.

Официальный API — `https://api.endlessnet.ru`, вход — `https://admin.endlessnet.ru`.
Обычная установка не требует JSON-профилей. Встроенный публичный root проверяет
подписанный bootstrap; root из сетевого ответа не принимается. Ключи устройства
и grants хранятся только в защищённом состоянии службы. Текущие права и лимиты
проверяются сервером отдельно от наличия личного Account.

## Ubuntu 26.04 amd64 без UI

Пакет `endlessnet-client` устанавливает команду `endlessnet` и службу
`endlessnet-client.service`. Для входа и подключения выполните
`sudo endlessnet up`. Ссылка из консоли открывается и на другом устройстве.
`sudo endlessnet status` показывает этап регистрации и фактический путь
Direct или Relay. `sudo endlessnet down` отключает туннель с сохранением
регистрации. `sudo endlessnet check-updates` проверяет доступный пакет через APT
и запрашивает подтверждение обновления.

Служба держит локальное состояние в `/var/lib/endlessnet-client`, а Unix-сокет
в `/run/endlessnet-client`. Пакет сохраняет состояние при обновлении и удалении.
Если установленный клиент APT 0.6.2 оставил старый `client.json`, пакет
останавливает обновление и сохраняет этот файл для отдельного перехода.

## Повторный вход зарегистрированного устройства

Owner-only IPC api/v0.7.0 предоставляет StartSessionLogin/GetSessionLogin и
GetSession с текущей сохраняемой попыткой. UI сохраняет request UUID до Start,
показывает доверенную native login ссылку и после reopen читает прежний результат.
Queries не меняют state, не запускают remote polling и не claim ownership.
Точный Start replay сохраняет request/proof/deadline даже после restart службы.
Закрытие UI не отменяет попытку и не выполняет Disconnect.

Служба проверяет, что новая сессия принадлежит исходному пользователю.
Профиль v10 сохраняет регистрацию, Node, ключи устройства и историю пользовательской сессии.
При обновлении локального хранилища удаляются старый регистрационный credential и записи его продления.
При восстановлении туннеля устройство подписывает свежий challenge Coordinator.
Для карты и объявления эндпоинтов используется полученная control-сессия.

Авторизация HTTP/trust, bounded worker lifetime и атомарное принятие результата
остаются у службы. Private native credentials/proofs не выходят в IPC или UI.
Очередь ограничена существующим MaxPending; original login/recovery budgets
не продлеваются. Capacity failure не удаляет прежние результаты и не даёт grants.
Наличие SDK/исходников не заменяет установленную приёмку Client/UI.

## Connectivity007 — транспортные компоненты в работе

Client закрепляет опубликованные Client API `v0.7.0`, Coordinator API `v0.12.0`
и Relay API `v0.4.0`. Проверка map v7 отдельно проверяет Relay credential по
текущему RELAY_CREDENTIAL trust purpose, субъекту и исходному сроку карты.
`RelayTransport` использует producer wire codecs, TLS 1.3/hostname verification,
ограниченные deadlines и текущие peer/lease gates. TLS Ready подтверждает только
соединение с Relay; зашифрованный peer frame ещё должен пройти AEAD/replay/source
проверку движка. Новая карта не продлевает bearer уже открытого сокета.

`relayMux` разделяет один TLS frame reader на bounded peer queues
(16 frames/64KiB на peer, общий max из MaxPeers). `relayCipher` сохраняет отдельный
baseline WireGuard канал для fallback и typed prepare/commit; его виртуальный
порт не открывает UDP listener и не публикуется как Direct endpoint. Control
проверяет текущие signed pair/generations/profile и исходную revision запроса, передаётся через
неблокирующую bounded очередь supervisor. TLS Ready ещё не выбирает Relay path.

`peerCipher` и виртуальные TUN adapters поддерживают существующий WireGuard и
AmneziaWG 3.1 из закреплённого `github.com/endless-net/tunnel-go` (MIT). Сборка получает приватный модуль через защищённый доступ на чтение. В Windows Direct-кандидаты используют виртуальные порты общего Wintun.
Декларативные параметры компилируются в закрытый whitelist UAPI; crypto timers
сохраняют upstream defaults, implicit junk отключён. Отдельный candidate bind
исполняет bounded prelude (literal/CSPRNG), учитывает входящий/исходящий probe
traffic с IPv4/UDP headers в 64KiB/candidate/cycle и проверяет исходные30s/3s.
Raw UAPI/CPS и downloaded executable code не принимаются.
Очередь виртуального канала ограничена 16 frames/64KiB; закрытие канала не
закрывает общий native TUN. AWG initial Read ждёт применения профиля и перечитывает
S4 offset перед первым пакетом; prepared endpoint refresh не меняет listen port.

Unit tests используют настоящую pinned криптографию WG/AWG поверх memory datagrams
и проверяют replay/source fences; native Windows unit/race/build также пройдены.
Direct factory требует verified current pair/profile assignment; numeric IPv4
endpoint берётся из map, listener port должен быть подтверждён её локальным
advertisement. Map renewal неизменного scope пары не сбрасывает срок/nonce;
смена grants/endpoints/identities/intent/profile отменяет пробу. Global revision
может меняться быстрее RTT: Echo/ACK сохраняет исходную revision запроса,
receiver проверяет текущую authority и границы от последней semantic смены до
current revision. Возврат прежних параметров не оживляет отменённую пробу.
Nonce challenge/echo использует опубликованный strict Control codec внутри
IPv4/UDP port0 и перехватывается в sink отдельного Direct cipher после
AEAD/replay/source checks. Каждый attempt выбирает собственный CSPRNG nonce;
peer-selected nonce и duplicate echo не создают новое подтверждение. Служебный
port0, включая malformed control, не передаётся приложению/OS.
История Direct принимает независимые own-nonce доказательства только одного
candidate/cycle; квалификация требует ≥3 подтверждений на интервале≥5s и ещё
действительную последнюю пробу. Повтор не меняет окно. Relay health имеет
отдельный тип доказательства, собственную challenge/echo и исходные сроки;
TLS Ready и ответы по Relay не квалифицируют Direct. Истечение Direct профиля
само по себе не отменяет отдельную текущую Relay authority.
Candidate negotiation сериализует prepare/prepared и commit/committed через
текущий Relay cipher. Меньший NodeID — инициатор; точные nonce transcripts,
квалификация Direct и current pair scope обязательны для activation token.
Lost ACK не создаёт outgoing activation у инициатора; early commit ждёт local
qualification, повторы не продлевают probe/cycle. Physical Direct mode принимает
single-use activation token и разрешает app queue только при current scope.
После qualified отправленного commit можно удержать receive-only eligibility:
это не разрешает app output. Завершение search budget не обрывает уже подтверждённый
data channel; expiry/revoke/endpoint change по-прежнему запрещают I/O.
Пакеты с устаревшим epoch отбрасываются из virtual queue до чтения движком.
`peerRoute` выбирает ровно один исходящий канал, принимает только собственную
Relay health proof или bilateral Direct activation, применяет hysteresis30s и
немедленный fallback при отказе. Смена выбора инвалидирует queued epoch;
неудачная отправка не повторяет тот же payload через другой движок.
Общий `TransportResources` создаётся один раз в Windows connection factory и
сохраняется между intent generations: ≤2*MaxPeers+2 engines, ≤2 transient engines
и ≤2 own pending probes. Legacy primary включён в этот предел; reservation
предшествует native effects и освобождается после фактического engine Close.
Relay/Direct factories и probes используют этот ledger и подключены к supervisor.
Retained receive-only Direct
продолжает занимать место.
Protected State format4 хранит success metadata без transport parameters/keys:
глобально≤256 hints, original success TTL24h, exact pair/context/profile binding,
RTT и stable span/count. Удалённые bindings, failure, неизвестный контекст и
clock rollback снимают приоритет; чтение/restart не продлевают TTL. Новый private format проверяется без конверсии предыдущих версий.
Хранилище само не подтверждает достижимость. Supervisor подключает отдельный
coalescing worker: один OS/Store вызов≤3s, current profile/intent и полный
разрешённый набор pair/profile перед каждым commit. Lookup меняет порядок свежих
проб; success записывается после own qualification и bilateral activation.
Source error/unknown context удаляют приоритет, TTL при чтении не продлевается.
Windows source использует NetworkGUID/interface GUID default IPv4 interfaces
и локальный HMAC-SHA256; zero GUID не наследует старую сеть. Raw SSID/IP и
network fingerprint не выдаются UI. Terminal source failure запрещает I/O до
bounded metadata purge; старый intent не меняет hints следующего поколения.
WindowsSession уже использует `packetSwitch`: единственный native TUN reader,
bounded virtual port для primary WG и общий current pair/lease ingress boundary.
Выбранный peerRoute не дублирует payload через primary при ошибке/отсутствии proof;
старый primary queue epoch не переживает замену маршрута. Isolated cipher sink
фиксирует node IDs/keys/IPs/generations и не сохраняется при смене этой привязки;
port0, malformed control и foreign source не выходят в OS. Directed stateful ACL
остаётся в native WFP. Primary Close закрывает только virtual port; Stop снимает
dynamic permits до закрытия общего native reader. Identity/address/remote intent
change пересоздаёт primary WG peer с остановкой старых crypto workers; endpoint
refresh сохраняет peer/session и требует нового endpoint proof.
`transportSupervisor` уже создаётся production WindowsSession, сохраняется при
coalesced initial source transition и принимает Refresh. Он владеет actual TLS
transport/mux/reserved WG channels, global probe admission и own-nonce health.
Перед первыми health probes создаются максимум два ещё неподтверждённых канала;
большая peer set не задерживает первый Relay из-за создания всех остальных engines.
Own peer proof выбирает Relay при отсутствии primary Direct; TLS Ready не выбирает
путь. Connect подтверждает локальное применение карты и объявление endpoint
в рамках исходного бюджета. Поиск путей продолжается в фоне, а исчезновение
всех путей само по себе не останавливает туннель.
Agent IPC передаёт отдельный relay_path_count. Missed health reply не разрывает
известную WG session только из-за удалённого offline gate; upstream session loss
снимает прежнюю proof и требует новую собственную challenge/echo.
Endpoint worker публикует compiled WG1/AWG3.1 capabilities. Historical ACK
восстанавливается исходными bytes/generation, затем отсутствие текущего
advertisement требует следующего explicit announcement. Пока actual Direct
listeners не подготовлены, endpoints — пустой набор, без выдуманных портов.
Новые обязательные ENV: `ENDLESSNET_CLIENT_CONNECTION_RELAY_DIAL_TIMEOUT`,
`ENDLESSNET_CLIENT_CONNECTION_RELAY_IO_TIMEOUT`,
`ENDLESSNET_CLIENT_CONNECTION_RELAY_HEARTBEAT_INTERVAL`. Defaults отсутствуют;
ограничения producer heartbeat и IOTimeout>HeartbeatInterval проверяются до SCM/I/O.
Общий MTU теперь≤65504, что выведено из максимального Relay frame и WG overhead.
Direct actor готовит listeners, немедленно сигнализирует endpoint worker и ждёт
подписанного подтверждения настоящего порта. Общий search receipt≤30s не
обновляется при смене кандидата; каждый кандидат имеет отдельный wire budget.
Поиск, bilateral activation, selected Direct health и backoff15–300s работают
при сохранении Relay. TLS dial вынесен из actor, поэтому не задерживает Direct
receipts. Временная source/map пауза не исчерпывает ещё не проверенный профиль;
незавершённое применение карты повторяется после открытия gate.
Первые Relay handshakes инициирует меньший NodeID; обе стороны затем обязаны
получить собственный Echo. Session observer устанавливается до запуска WG peers:
upstream не воспроизводит прошлые события для позднего callback.
Status.peer_transports передаёт UI текущие публичные path/engine/profile revision,
search/backoff и finite reason key. Snapshot отделён от actor, stale generation
и временный fence не выдают старый путь за текущий. Пустой набор профилей не
объявляется доказательством необходимости обновить binary.
Итоговая сверка бюджета повторных проб retained channels и поведения при частой
общей NetworkRevision ещё требуется. Memory crypto fixtures
проверяют обычный WG и блокировку WG с выбором AWG, сохраняя Relay payload;
сквозная работа установленной пары при реальной фильтрации не подтверждена.

## Connectivity005 — локальное состояние

Protected state format2 хранит last Connect/Disconnect intent, поколения и журнал
собственных сетевых ресурсов отдельно от регистрации. Обычный Windows startup
прямо мигрирует format1→2 под тем же DPAPI/installation binding, затем читает
только текущий формат. Ключи, owner, original enrollment и credentials сохраняются.
Current state не перезаписывается; missing/corrupt/unknown state не reset.

Журнал содержит prepared/applied/removing adapter/address/route/filter records;
Disconnect сохраняет незавершённую очистку прежнего поколения. Он не разрешает
трафик и не доказывает применение или отсутствие ресурсов ОС. IPC handlers
Connect/Disconnect сохраняют accepted request(instance/revision), generation и
исходный срок до dispatch. Повтор running/applied intent присоединяется без записи
и продления срока; явный повтор после terminal failure получает новое поколение.
Windows runtime подключает actual factory и обязательный connection worker.
GetStatus связывает сохранённое намерение с current generation worker observation.
Без такого наблюдения показывает unknown application/recovering.

WindowsSession.Restore требует отдельный context с конечным сроком до30s и sealed
map receipt после создания session в том же clock epoch. Старый истёкший Connect
deadline не переносится и не переписывается; cached map/cursor не восстанавливает
authority. Factory связывает cleanup, fresh full fetch и Restore.

`internal/app.ConnectionWorker` реализует daemon lifetime для одного active
profile: последний durable target, join повторов, cancellation прежнего поколения
и bounded startup/Connect/Disconnect. Polling перечитывает intent после потерянного
commit ACK/wake, но не повторяет terminal generation. Следующий owner ждёт старого
cleanup; при ошибке Close исходный owner удерживается для явного retry. Pending
Disconnect имеет собственный срок даже при зависшем старом apply. Caller wait
не владеет session lifetime. Session backend должен подтвердить fresh authority,
local apply и Direct path; unit backend этого worker подставной. Runtime подключает
NewWindowsConnectionFactory и проецирует worker observation в status/events.

Статус различает accepted intent, подтверждённое session apply, Direct transport
evidence и offline existing-only permission. Один listener не даёт CONNECTED.
Native transition возвращает unknown без ожидания SDK mutex; stale profile/
generation observation отбрасывается. Ошибка попытки сохраняется после успешной
очистки, а ошибка очистки отображается отдельно. Категории permission/conflict/
apply/path/control/access/cleanup/clock не содержат raw backend text. Срок node
credential показывается отдельно от user session. CONNECTION capability объявляется
при подключённых runner/observation; selected-profile authority проверяется RPC.

WatchEvents начинает с caller-filtered runtime/status SnapshotEvent, sequence1.
Далее отправляет full status и domain invalidations; профиль инвалидирует его
cached domains, смена bootstrap capability/access выдаёт новый SnapshotEvent.
Sequence строго растёт в пределах stream; reconnect начинает новый snapshot.
Metadata revision остаётся монотонным durable Store CAS: volatile observation
между writes упорядочивается sequence, без искусственных persistent writes.
Sampling interval берётся из CONNECTION_POLL_INTERVAL. Queue64/8MiB включает
in-flight send; overflow завершается typed LIMIT_EXCEEDED, без скрытой потери
уже поставленных событий. Отмена/закрытие stream не меняет accepted intent.
Эти projections не доказывают доступность прикладного ресурса или native drift
acceptance; real OS mutations/packet classification остаются непроверенными.

Direct observation теперь использует pinned wireguard-go callbacks: usable session
keys плюс inbound transport/keepalive после decrypt/replay-check от configured
endpoint. Одно Established/listener не подтверждает путь. Binding tokens отвергают
late callbacks после endpoint change/remove/readd; unannounced endpoint roaming
не принимается. Handshake инициируется один раз, retry timers принадлежат движку;
повторные keepalive требуют current send keypair. Native WaitDirect не держит
session mutex во время ожидания, проверяет current intent/map/budget перед ответом
и оставляет Complete worker. Это transport evidence, без обещания TCP/UDP-ресурса.
Actual crypto/in-memory и local-only UDP fixtures проверены отдельно от native
Wintun/routes/WFP и двух устройств; native packet acceptance не подтверждена.

Factory получает signed full snapshot с сохранением anti-rollback cursor, применяет
native session, проверяет bound port, сохраняет endpoint ACK и ждёт Direct.
Renewal после потерянного ACK повторяет тот же frozen request/generation.
Если recovered ACK истёк или описывает прежний endpoint, до Direct требуется
отдельный next-generation announcement. Один announce ограничен двумя dispatch,
исходный Connect budget не обновляется; uncertainty останавливает цепочку.
Потеря stream или новая карта немедленно закрывают packet gate; старый native completion
не снимает блокировку более нового source epoch. Offline сохраняет только
ограниченные original authority existing flows. Revoke/overflow прекращают доступ.

Все параметры `ENDLESSNET_CLIENT_CONNECTION_` обязательны, без defaults:
`ENDPOINT`, `LISTEN_PORT`, `MTU`, `ROUTE_METRIC`, `MAX_PEERS`, `MAX_RULES`,
`MAX_PROTECTED`, `MAX_INVENTORY_ROWS`, `MAX_INTERFACES`, `MAX_QUEUED_MAPS`,
`MAX_MAP_BYTES`, `MAX_STREAM_RECORDS`, `MAX_CALLS`, `MAX_STREAMS`,
`READ_IDLE_TIMEOUT`, `ENDPOINT_TTL`, `RENEWAL_INTERVAL`, `RETRY_INTERVAL`,
`PROBE_INTERVAL`, `POLL_INTERVAL`, `DAD_POLL_INTERVAL`,
`TRANSACTION_WAIT`, `APPLY_TIMEOUT`. `ENDPOINT` задаёт предпочтительный адрес
объявления в формате IPv4:port. Активное объявление получает порт открытого
сокета. Внешнее STUN-сопоставление учитывается отдельно. TTL не более300s,
renewal раньше expiry, apply не более30s.
После сбоя подключения Windows Client отводит на каждый проход фоновой очистки
30 секунд. Срок задан в коде. При остановке службы действует общий предел STOP_TIMEOUT. Parsing не обращается к сети/ОС.
Один native Clock с epoch runtime UUID используется Controller/Worker/Session.
Fx связывает IPC, enrollment и connection как три обязательных цикла. Ошибка
очистки при остановке не скрывается cancellation и завершает shutdown ошибкой.

Accepted request также сохраняет ClockEpoch и lower/upper uptime receipt. Worker
считает30s/10s от исходного counter, включая задержку до wake и suspend; новый
epoch/небезопасные часы не превращаются в wall-clock fallback. OperationBudget
передаётся в context и обязателен для native Start/Restore. Initial Start сверяет
exact accepted receipt, Lease проверяет бюджет перед TUN/UDP I/O, а final activation
проверяет его ещё раз. Local Start сам не завершает бюджет: до timely Direct
decision остаётся30s предел. Complete не продлевает signed authority; после него
срок карты/offline/revoke продолжают действовать отдельно. Production composition
передаёт общий WindowsClock и ожидает Direct confirmation.

`internal/connectivity` проверяет подписанные full snapshot/resync через producer
SDK: exact device context, current purpose trust, directed ACL и IPv4/Direct
ограничения. Anti-rollback cursor сохраняется под Connect generation/state CAS;
heartbeat/replay не новое подтверждение права. HTTP consumer передаёт только
control-сессию устройства, обрабатывает bounded NDJSON и exact endpoint ACK; durable
preparation/sent marker/ACK сохраняют исходный запрос при uncertainty. Endpoint
ACK не даёт traffic authority и не продлевается повтором. Daemon factory связывает
refresh/renewal и native apply; отдельный adapter check не означает рабочий tunnel.

Volatile Lease ограничивает authority original receipt/expiry и запрещает новые
flows при недоступном control plane. Revoke/cancel/небезопасные часы прекращают
доступ. Windows clock читает suspend-inclusive interrupt time; restart не
восстанавливает grant. Engine требует Lease и проверяет срок после TUN Read,
перед OS Write и перед UDP Send после шифрования. Dropped packets не ожидают
нового права. Lifetime guard не определяет, какой поток был ранее разрешён.

`internal/dataplane` подключает `github.com/endless-net/tunnel-go/wireguard/device` к предоставленным TUN/UDP
bind. Peer refresh сохраняет engine sessions, удаляет исчезнувшие peers и не
экспортирует UAPI/private key. Ошибка обновления закрывает движок. Windows adapter,
routes, directed filters и Client lifecycle соединены через WindowsSession;
unit fixture использует TUN/bind без OS handles и не доказывает сетевую связь.

Engine принимает фиксированный или автоматически выбранный UDP-порт. Обновление
карты сохраняет открытый сокет. Bind wrapper проверяет возвращённый порт и функции
приёма. `BoundPort` сообщает фактический порт локального сокета. Доступность
Direct подтверждается отдельным двусторонним обменом.

Windows amd64 packaging включает официальный Wintun0.14.1 `wintun.dll` и лицензию
по exact archive/file SHA256 из `internal/wintundriver/manifest.json`.
`internal/wintundriver.Load` проверяет adjacent DLL до загрузки, удерживает её и
предков пути от замены/rename, запрещает reparse/UNC и ранее загруженный same-name
module. Зависимости DLL ищутся только в System32; непроверенная замена не выбирается.
Upstream DLL logger выключается до adapter calls. Isolated native load/version
проверены без создания адаптера или установки драйвера. WindowsTUNFactory вызывает
Load, проверяет GUID/name conflicts до и после protected preparation, создаёт новый
TUN и передаёт его только после measured GUID/LUID receipt ACK. Повтор existing
journal запрещён; uncertain/late result закрывает исходный creation handle.
ConfirmAbsent отдельно проверяет native inventory; Close не считается очисткой.
Factory подключена через WindowsSession; native adapter mutation пока не проверена.

Сборка Windows amd64 также включает WireGuardNT 1.1 (`wireguard.dll`) и
`WIREGUARD-NT-LICENSE.txt`. SHA-256 архива и обоих файлов закреплён в
[`wireguard-nt.json`](internal/wintundriver/wireguard-nt.json). При подготовке
устройства для одного пира Client проверяет DLL рядом с исполняемым файлом.
Конфигурация выключенного адаптера содержит ключ этого пира, один разрешённый
адрес /32 и локальный UDP endpoint. Включение адаптера в штатный поиск Direct
и проверка трафика через WireGuardNT остаются открытыми.

WindowsCleanup объединяет recovery старого журнала: bounded context, native
adapter absence, removing commit, сверка IP rows, persistent WFP cleanup и retire.
Whole-journal/revision fences сохраняют новую intent и регистрацию. Live/recreated
adapter, leftover row, unknown WFP child или lost ACK оставляют незавершённый
journal; cached permits/keys не восстанавливаются. Live owner должен сначала
отозвать Lease и закрыть engine/TUN/dynamic handles. Recovery подключена
к startup/Disconnect через factory; privileged native deletion пока не проверена.

WindowsSession объединяет initial Start/Stop: verified map/current trust/intent
fences, paused packet I/O, durable cursor/TUN/filter/IP receipts, own-interface
MTU, DAD readiness, exact /32 routes, actual WG engine и confirmed listener.
Dynamic exceptions освобождаются до TUN, затем запускается journal cleanup.
Pause не продлевает Lease; late/uncertain result не активирует доступ. Подписанная
карта и настоящий Store проверены в unit composition с fake native API и inert
TUN/bind. Refresh сохраняет unchanged peer objects/permit IDs, сверяет и меняет
только необходимые /32 routes; старые packet deny scopes остаются до teardown.
Offline устанавливает reauthorization-only policy без нового Confirm/продления
Lease; свежая подписанная карта может возобновить online. Stop прерывает update,
любая uncertainty оставляет cleanup journal и не восстанавливает старый grant.
Status/events wiring выполнено; privileged WFP/flow classification этой
композиции пока не проверены.

Windows WFP adapter готовит own-LUID directed TCP/UDP ALE rules и меняет их через
отдельную dynamic session/write transaction. Offline rules требуют reauthorization;
empty grants запрещают доступ. Ownership mismatch и uncertain commit не дают
успеха или автоматического повтора. Adapter подключён через WindowsSession/journal;
unit/ABI fixtures не подтверждают фактическую фильтрацию ОС.

IP Helper adapter готовит отдельный local /32 и peer /32 routes, проверяет conflicts
до Create и GUID/LUID/actual proof перед Delete. DAD readiness отделена от receipt
создания. Intrinsic local route receipt сохраняется с address record; позднее
наблюдение служит cleanup metadata. Cleanup-only context не восстанавливает grant
и не позволяет Create. Runtime подключает WindowsSession; actual mutations не
проверены, выполнено только read-only чтение native tables.

Packet guards дополняют ALE ACL: protected IP разрешён только через actual owned
interface index/LUID. Removing journal IP не теряет guard. Teardown сначала
снимает permits, затем удаляет guards после native absence check. Persistent
deny tier отделён от dynamic permits; kernel ID запретов записываются в protected
prepared journal до BFE commit. Recovery восстанавливает только cleanup context,
проверяет exact proof/ID и не создаёт permits. При uncertain abort отдельный
ReleaseForRecovery закрывает handles, сохраняя committed denies. Подключение к
daemon выполнено; фактическая WFP classification/process-loss проверка не выполнена.

## MVP v0: собираемая поставка

Общая точка входа `cmd/client/main.go` разбирает команды и проверяет метаданные
сборки. На Windows платформенный запуск собирает protected state, enrollment,
connectivity005, Windows IPC и lifecycle через `clientapp.NewWindows` и запускает SCM host.
При неожиданном завершении службы Service Control Manager записывает в системный журнал код первого завершившегося обработчика. Код 5 обозначает локальный IPC, 6 — регистрацию узла, 7 — управление соединением, 8 — вход в сеанс. Код 4 означает, что приложение запросило остановку без указания обработчика.

Обязательные ENV и build metadata проверяются до обращения к SCM; отсутствующее
state при обычном запуске не инициализируется. Явная offline-команда `client init-state`
создаёт только пустое protected state с теми же validated ENV и build metadata.
Её выполняют под настроенным ServiceSID в заранее подготовленном каталоге с
проверенным owner/DACL; команда не создаёт каталог, не меняет ACL и не устанавливает
или запускает службу. Existing/corrupt state не перезаписывается, migration/reset
и генерация keys/attempt/credentials не выполняются. Для v0.6 эта команда не является
переходом на новую версию. Установка и запуск установленной службы здесь не выполняются.
На Linux эта точка входа запускает headless runtime под systemd. Для macOS
релизная сборка создаёт отдельные архивы `darwin-amd64` (Intel) и
`darwin-arm64` (Apple Silicon). В каталоге распакованного архива
выполните от обычного пользователя `bash install.sh`. Установщик использует
`sudo` для системной службы и привязывает управление к UID установившего пользователя.
Для исходного комплекта без готовых помощников нужны Xcode Command Line Tools.
Пакет из задания macOS Client уже содержит оба помощника.

После установки откройте Client UI либо выполните `/Library/EndlessNet/endlessnet up`
и подтвердите вход по выведенной ссылке. Команды `status` и `down` показывают
состояние и отключают туннель. Для проверки доступа к Windows используйте
`ping -c 4 <IP-устройства-в-EndlessNet>`, если политика и брандмауэр разрешают ICMP.
Служба работает через launchd, хранит ключ шифрования состояния в системной
связке ключей и создаёт utun для IPv4-адресов устройств. Поддерживаются
маршруты к отдельным узлам и DNS для назначенных доменов. Режимы выхода
в интернет через другой узел, глобальной замены DNS и маршрутизации подсетей
в этой сборке для Mac не поддерживаются. Для остановки используйте
`sudo launchctl bootout system/ru.endlessnet.client`. Для повторного запуска
выполните `sudo launchctl bootstrap system /Library/LaunchDaemons/ru.endlessnet.client.plist`.
Approval/recovery, legacy adoption и системная приёмка003 ещё не завершены.

Private browser approval state хранит исходный device-only request и receipt под
тем же OS protector. Явный browser class допускает name-only pending; original
keys/UUID/token/decision/deadlines не заменяются при retry/reopen. Наблюдение
approved/enrolled не даёт credential. Native direct registration отвергает browser
class. Pure PrepareApprovalState не выполняет I/O; product entrypoint через IPC/UI
ещё не добавлен. NewWindows связывает executor/worker для восстановления уже
сохранённого browser-класса. Обязательный `ENDLESSNET_CLIENT_APPROVAL_BASE` задаёт
trusted HTTPS URL, совпадающий с private state; defaults или URL из ошибки нет.

Standalone ApprovalExecutor сохраняет marker до original Create/Poll/Complete и
атомарно принимает snapshot/context/verified credential. Lost reply/local ACK
восстанавливаются с тем же input/token и fixed recovery. NewApprovalEnrollmentWorker
явно включает browser phases и startup recovery; прежний constructor их не
исполняет. Current purpose trust/signature проверяются перед credential commit;
Cancel не запускает новый remote вызов. Это consumer core с transport fixtures,
не сквозная проверка actual Coordinator/Management или активация службы.

Isolated Windows App/HTTPS/DPAPI/IPC fixture проверяет два lifetimes для lost Create
и lost Complete: original identity/request/token/deadlines сохранены, результат
durable, IPC показывает registered/disconnected и только flags наличия credential/
fingerprint. Installed service/state не используются. Client API0.2.0 определяет
EnrollmentBrowserAction как Identity URL; Coordinator approval action требует
отдельного API-first amendment вместе с выбранным product entrypoint.
Профиль модулей и артефактов: [.ci/profile.json](.ci/profile.json).
Helper build/publish требует чистый committed checkout до и после сборки.
Output размещается вне checkout либо в ignored каталоге `.artifacts`.
Локальные изменения проверяются командой check; они не публикуются как bytes HEAD.
Branch CI проверяет код и собирает outputs. Push обычного v0.MINOR.PATCH выпускает
runtime/source; независимый api/v0.MINOR.PATCH — только API/SDK, где объявлено.
Новая v0-линейка не поддерживает обратную совместимость, включая patch;
прежние форматы не конвертируются и не принимаются новым runtime.

Build helper закрепляет version/tag, exact clean commit и дату commit в Windows
бинарнике. IPC digest проверяется по descriptor опубликованного Client SDK0.2.0,
его resolved version/directory и Origin.Hash. Проверки и ограничения описаны в
[AGENTS.md](AGENTS.md); успешная сборка не является продуктовой приёмкой.

Исторический Windows integration test
`TestWindowsRuntimeAgainstActualOwnerChain` принимает путь
`ENDLESSNET_CLIENT_OWNER_CHAIN_FIXTURE` к Temp JSON с `address` (loopback), `ca`
(base64 PEM), `bootstrap` (base64 канонический Signing JSON) и `bootstrap_root`
(base64 32-байтного открытого ключа Ed25519). Этот opt-in fixture пока не
адаптирован к текущему ML-DSA-65 runtime и не входит в unit-приёмку; его прежний
root не принимается текущим runtime. Целевой bootstrap использует1952-byte
ML-DSA-65 public key из независимой доверенной поставки.
Внешний изолированный fixture
готовит Account/Network и native session, явно заданные в test source. Проверка
использует настоящие DPAPI/pipe, List/Select через SDK, теряет committed response
и восстанавливает тот же outcome после нового App lifetime. Без explicit input
этот test пропускается; обычный unit gate не доказывает cross-owner acceptance.
Installed Client, его state, системные roots и SCM installation не используются.

Optional поле `browser_simulator` задаёт адрес loopback controller тестового
браузера. В этом режиме initial profile содержит только подготовленное доверие
серверу: ключи/попытка создаются настоящим IPC `Enroll`, native session выдаёт
Identity после PKCE/callback, затем выполняются List/Select и registration recovery.
Controller readiness проверяется отдельно; login POST не повторяется автоматически.
VK wire fixture не означает вход через настоящий аккаунт VK.

`TestWindowsUIAgainstActualOwnerChain` дополнительно запускает opt-in Flutter
controller/panel test через настоящий pipe. Нужны explicit
`ENDLESSNET_CLIENT_UI_OWNER_APP` и `ENDLESSNET_CLIENT_UI_FLUTTER_ROOT`; обычные
Client build/unit checks не требуют UI или Flutter. Два lifetimes сохраняют
Client keys/request/deadlines и UI correlation journal без второго enrollment.

## Установка на Ubuntu

Для Ubuntu26.04 LTS amd64 используется существующий APT-репозиторий.
Из checkout Client запустите `sudo sh scripts/install.sh`.
[Скрипт](scripts/install.sh) подключает signed-by источник и вызывает
`apt-get install endlessnet-client`; запуск службы выполняет сам пакет.
Это APT-установка без ручной распаковки или сборки бинарника.
Проверка команд без изменения системы: `go test -short ./scripts -run TestAptBootstrap`
в Ubuntu26.04. Проверка реальной установки на отдельном хосте ещё требуется.

Скрипт также устанавливает команду `endlessnet` в `/usr/local/bin`.
Проверка обновлений: `sudo endlessnet check-updates`.
Команда обновляет APT-индекс, показывает установленную/доступную версии и
спрашивает подтверждение. Только ответ `y`/`yes`/`да` запускает APT upgrade;
отмена и EOF ничего не устанавливают. Данные пакета не удаляются.
Unit-проверка команды: `go test -short ./scripts -run TestCheckUpdates`.

## Подключение Windows-установщика

Внутренние entrypoints `installed-init` и `installed-run` требуют SYSTEM и
используют встроенные настройки клиента и необязательный файл переопределений.
`installed-init` использует существующую строгую инициализацию: существующий
state не заменяется. MSI должен вызывать её только для новой установки.
`installed-run` запускает тот же Windows runtime с этими настройками.

`ENDLESSNET_CLIENT_RUNTIME_INSTANCE_FILE` задаёт путь публичного файла UUID
текущего IPC instance. Parent создаёт MSI: SYSTEM/Admin могут писать, UI может
читать; каталог state остаётся закрытым. UUID публикуется после IPC startup
и удаляется при остановке только если принадлежит текущему процессу.
Это адрес подключения, а не подтверждение identity или прав пользователя.

Для builder доступен `validate-config`: проверяет текущие environment settings
и build identity без открытия/создания state и без запуска службы.

Служба читает `%ProgramData%\EndlessNet\Client\config.json` при запуске.
Файл содержит только переопределения в виде строк. Пример для подробных логов:

```json
{"ENDLESSNET_CLIENT_LOG_LEVEL": "debug"}
```

При отсутствии файла применяются значения из кода. Ошибка чтения или разбора
останавливает запуск. MSI сохраняет ID установки и SID владельца в
`HKLM\SOFTWARE\EndlessNet\Client`. В общей поставке адрес сервера берётся из `launch-policy.json`.
При первой регистрации без профиля служба создаёт UUID и сохраняет его вместе с заявкой.
UI получает активный профиль из локального Client API.

Настройка `ENDLESSNET_CLIENT_CONNECTION_LISTEN_PORT` управляет общим UDP-сокетом
на Windows и Linux. На Windows её можно задать в `config.json`, на Linux — в
окружении службы.

| Значение | При запуске туннеля |
| --- | --- |
| Отсутствует, `auto` или `0` | Сначала пробует сохранённый локальный порт последнего подтверждённого Direct для профиля. При занятом порте или отсутствии записи ОС выбирает свободный. |
| `default` | Занимает фиксированный UDP 52888. |
| `random` | Просит ОС выбрать свободный UDP-порт без учёта сохранённого порта. |
| Число от `1` до `65535` | Занимает указанный фиксированный порт. |

Если фиксированный порт занят, запуск туннеля завершается ошибкой. После свежего
подтверждения Direct клиент сохраняет фактический локальный порт общего сокета
в защищённом состоянии профиля.

## Самостоятельный Windows Client без UI

`scripts/build-windows-installer.ps1` использует [msibuild](https://github.com/endless-net/msibuild) для сборки MSI службы и консольного
`endlessnet.exe` без Flutter/Client UI. Нужны Windows, CMake/MSVC, Go 1.27.5 и системный makecab.exe,
готовый Windows x64 runtime bundle и собранный CLI:

```powershell
go build -o C:\Temp\endlessnet.exe ./cmd/endlessnet
./scripts/build-windows-installer.ps1 -ClientBundle C:\Temp\client-bundle `
  -Cli C:\Temp\endlessnet.exe -Version v0.9.0 -OutputDir C:\Temp\client-msi
```

Это пример версии для локальной сборки, не объявление опубликованного релиза.
Client и CLI должны быть собраны с одним опубликованным Client API; builder
проверяет x64 PE и сравнивает exact descriptor SHA256 через `client print-contract`
и `endlessnet --print-contract`. Неподдерживаемый режим или несовпадение дают отказ.
Затем запускается настоящий `client.exe validate-config` без изменения
SCM/state. Общий API по умолчанию — `https://api.endlessnet.ru`; необязательный
`-Server` принимает только HTTPS origin. Пользовательские JSON-профили не нужны.

MSI содержит только Client, CLI, Wintun и его лицензию, добавляет каталог CLI в
системный PATH и устанавливает одну службу `endlessnet-client` под SYSTEM.
MSI проверяет Windows 11 x64 и сохраняет SID установившего пользователя.
Клиент при запуске выбирает локальный IPv4, отдавая приоритет интерфейсам
с маршрутом по умолчанию. При обновлении сохраняются разрешённый SID и файл
переопределений администратора.

Protected state и InstallationID сохраняются при удалении/обновлении; state
доступен только SYSTEM. `installed-init` вызывается только для новой установки,
существующий state не сбрасывается. Путь с reparse point или чужая существующая
служба дают отказ. У standalone MSI собственный UpgradeCode: сначала необходимо
штатно удалить прежнюю общую установку EndlessNet через Windows, сохранив данные;
два продукта не могут одновременно владеть одной службой. Добавление UI к этой
поставке потребует отдельного согласования установщиков, не запуска второго daemon.

По умолчанию получается неподписанный development MSI. `-Sign` требует доступный
publisher certificate и подписывает MSI, не меняя доверенные хранилища Windows.
Production root, подписанный server bootstrap и серверное назначение дефолтной
сети не создаются установщиком; их отсутствие не разрешает обход доверия.
Сборка MSI не подтверждает готовность полного `endlessnet up` или соединения.

Проверка packaging без установки: `go test -short ./scripts/installer`.
Реальная установка/обновление и сохранение DPAPI identity требуют отдельной
Windows-проверки; обычная сборка не запускает MSI и не меняет службу.

### Метрики времени подключения, синхронизации и входа

По умолчанию служба сохраняет эти измерения локально. Для отправки агрегатов задайте службе `ENDLESSNET_CLIENT_TELEMETRY_EXPORT=otlp-metrics` и полный HTTPS-адрес OTLP/HTTP для метрик в `ENDLESSNET_CLIENT_METRICS_ENDPOINT`. По умолчанию `ENDLESSNET_CLIENT_METRICS_INTERVAL` равен `1m`, а `ENDLESSNET_CLIENT_METRICS_TIMEOUT` — `5s`. Их можно переопределить; положительный тайм-аут должен укладываться в интервал. Обе длительности задаются в формате Go, например `1m` и `5s`.

Отправка требует действующего разрешения Account в принятой и применённой подписанной карте активного профиля. При отзыве разрешения, истечении карты или смене Account служба отбрасывает накопленные измерения прежнего контекста. Метрика `client.performance.duration` содержит количество измерений и их суммарную длительность в секундах по этапам `connection`, `sync` и `login`.

### Назначенный DNS в Linux

Для назначения DNS служба использует systemd-resolved и локальный stub 127.0.0.53. В /etc/resolv.conf этот адрес должен быть единственным сервером имён. Для чтения и применения параметров интерфейса службе нужны busctl и resolvectl. Домены и адрес локального обработчика действуют на туннельном интерфейсе. После смены карты Client перечитывает конфигурацию в systemd-resolved. Если параметры интерфейса изменены вручную или частная зона уже назначена другому интерфейсу с тем же либо более узким суффиксом, применение завершается конфликтом. Назначения MagicDNS, HTTPS-сертификатов и обслуживания собственного суффикса пока отклоняются.

### Объявление маршрутов М05

Служба маршрутизирующего узла читает переменную окружения `ENDLESSNET_CLIENT_ADVERTISED_CIDRS_<ID регистрации>`. Суффикс — локальный `AttemptID` этой регистрации без дефисов, буквами верхнего регистра. Значение содержит канонические CIDR через запятую без пробелов, например `10.20.0.0/24,10.30.0.0/24`. После изменения окружения перезапустите службу. Пустое значение снимает все объявления узла при следующем обновлении endpoint. Каждый префикс требует одобрения в своей сети. Включайте маршрут по умолчанию только явно.

### Исполнитель HTTPS-публикаций М07

Артефакт `endlessnet-proxy` для Linux amd64 запускает клиентскую службу с HTTPS-proxy на выделенном зарегистрированном узле. Процесс владеет обычным локальным IPC, состоянием регистрации и туннелем Client. Для его запуска требуется свободная блокировка службы этого узла.

В `/etc/endlessnet-proxy/config.json` укажите `public_address` с конкретными IP и портом, `account_id`, `network_id`, `node_id`, `proxy_id`, HTTPS origin Management в `management_origin`, URL каталога ACME в `acme_directory` и согласованный оператором URL условий в `accepted_terms_url`. Management должен разрешить этому SPIFFE workload обслуживать указанные идентификаторы. Workload API предоставляет сертификат и корни доверия. Для проверки домена по TLS-ALPN-01 внешний порт 443 должен вести на публичный сокет исполнителя.

Ключ учётной записи ACME хранится в `/etc/endlessnet-proxy/acme-account.pem` в формате PKCS#8 PEM с доступом только для root. Каталог конфигурации и файл настроек принадлежат root и допускают запись только владельцу. Proxy сохраняет сертификаты и ключи доменов в `/var/lib/endlessnet-proxy` с правами каталога 0700.

Публичный сокет принимает анонимные запросы. Для доступа по группе узел обращается с тем же именем TLS к адресу proxy в туннеле на том же порте. Настройка разрешения имени на таком узле должна приводить к этому адресу. Proxy сверяет отправителя с картой сессии и передаёт разрешённый запрос через интерфейс туннеля.

Формат диагностического журнала Client фиксирован: UTF-8 JSON Lines. Параметр ENDLESSNET_CLIENT_LOG_FORMAT удалён; LOG_LEVEL и ограничения очереди/записи сохраняются. Режим ENDLESSNET_CLIENT_TELEMETRY_EXPORT по-прежнему управляет отправкой агрегированных метрик.

## Значения по умолчанию

Каждый поддерживаемый параметр имеет явный default. Полный точный список env-значений задаётся тегами envDefault в [Windows Config](internal/app/config_windows.go), [ConnectionConfig](internal/app/connection_config_windows.go) и [TelemetryConfig](internal/app/telemetry.go); для CLI приоритет имеют явные флаги. Пустой default означает отсутствие адреса, секрета, списка прав или факта установки. Если такие данные обязательны для выбранного режима, Validate отклоняет запуск до обслуживания запросов. Defaults не подставляют действующие секреты, не включают сбор без согласия и не обходят проверку полномочий. Корректные overrides сохраняются; некорректное непустое значение вызывает ошибку.


## Подготовка гибридного туннеля

Рабочая версия закрепляет Client API0.25.0 и Tunnel Go0.3.0. Для WG/AWG
запрашивается только noise-ikhfs-psk2-x25519-mlkem768-chachapoly-blake2s;
profile/capability version2 независима от ControlVersion1. Native kernel
backends без этой suite не используются. Requested suite и фактический suite
выведенного keypair отображаются отдельно; закрытая или устаревшая сессия
не сохраняет признак established.

Это ещё не готовый runtime-выпуск. Published Coordinator API0.79 закреплён;
подписи и peer certificates используют ML-DSA-65. Protected state14 принимается
только в текущем формате: проверка не меняет байты, старые ключи/Node не
переносятся. Нужна новая регистрация; старые локальные данные автоматически не
удаляются. Recovery worker, capsules и identity rebind отсутствуют.
Установленный Client и production не переключены.
Гибридный обмен защищает конфиденциальность записанного трафика; он сохраняет
классическую X25519 аутентификацию handshake и не заявляет более широкой гарантии.


Постквантовый bootstrap root входит в daemon как явный доверенный build input.
Runtime release получает `ENDLESSNET_CLIENT_BOOTSTRAP_PUBLIC_KEY` из repository
variable `CLIENT_BOOTSTRAP_PUBLIC_KEY`: ML-DSA-65 public key1952 bytes,
canonical base64url без padding. Сборка проверяет материал и закрепляет его только
за `https://api.endlessnet.ru`; runtime повторяет проверку. Отсутствующий/неверный
root блокирует выпуск и запуск, прежний Ed25519 root не используется. Материал
передают через независимую авторизованную поставку, а не HTTP bootstrap ответ.
Настоящий production key этим изменением не создаётся и repository variable
не устанавливается; до его доверенной доставки runtime выпуск не готов.


Native login обслуживает только обычную сессию original registered user.
Published Client API0.25 закреплён; контракт допускает только USER_SESSION.


## Повтор истёкшего входа

После подтверждённого истечения native login до получения пользовательских
полномочий и отправки регистрации явный новый Enroll с новым request_id
сохраняет профиль и ключи устройства. Исходная попытка остаётся доступной по
прежнему request_id/attempt_id; её точный повтор возвращает прежний исход.
Неизвестный результат, незавершённый запрос и начавшаяся регистрация запрещают
замену. CLI up продолжает исходную попытку и не создаёт новую автоматически.
