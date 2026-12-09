# Client API: контрактный candidate

## Кандидат: обязательная hybrid suite

Для 026/FR-019–023 профиль транспорта и capabilities переходят на version2. Обязательное поле `crypto_suite` имеет единственное допустимое значение `noise-ikhfs-psk2-x25519-mlkem768-chachapoly-blake2s` (`transport.HybridSuite`); оно независимо от `engine`, `protocol_version` и AWG masking parameters. Отсутствующий, неизвестный или классический набор отклоняется без default/fallback. Выбор требует совпадения полного Profile/Capability у обоих устройств и подписанного назначения Coordinator. Поддержка формата SDK не является объявлением готового криптодвижка.

`transport.Version=2` относится к profile/capabilities. Служебные peer-control сообщения сохраняют самостоятельный `transport.ControlVersion=1`; runtime не подставляет туда версию profile. ProfileDigest включает suite через канонические bytes. Контрактные векторы проверяют оба движка и отсутствие downgrade. Лимит1200 байт относится к prelude, не ко всем WireGuard handshake packets.

`PeerTransportStatus.requested_crypto_suite` показывает назначенную suite; `established_crypto_suite` — только фактически подтверждённую suite действующей peer session. До подтверждения либо после утраты сессии второе поле пусто. Наблюдение связано с теми же peer/path/channel generation; конфигурация сама по себе не подтверждает handshake. Эти поля не заявляют постквантовую аутентификацию классической X25519 части WG/AWG.

Кандидат подготовлен в отдельном checkout от remote main `ca9d445974f9c214a0e1175ce3e38405e494d0fd`; исходный published API `api/v0.22.0`, commit `4314a1a5d2b9d4dde1e25a23b38e2c153d0abd8e`. Runtime и локальные пользовательские правки другого checkout не переключены. API ещё не опубликован. Descriptor собирается точной CI-командой `buf build --as-file-descriptor-set -o client.binpb`; стандартный Buf image не является этим артефактом.

## Статистика проверок выбранного пути

`PathCandidate.probe_statistics` передаёт результаты служебных шифрованных
round-trip проверок выбранного Direct/Relay до пира. Процент равен
`100 * timed_out / completed`. Ожидающая ответа проба в знаменатель не входит.
Повторы с тем же nonce — одна проверка; локальный отказ отправки, отмена,
ограничение бюджета и потеря допуска не являются сетевым таймаутом.
При смене выбранного пути, эндпоинта или шифрованного канала начинается новое
окно. Счётчики относятся к этим проверкам, а не ко всему прикладному трафику
и не к отдельному ICMP из UI. Отсутствие поля означает отсутствие завершённых
проверок в текущем окне. При отсутствии выбранного пути поле не публикуется.
`PeerTransportStatus.selected_candidate` передаёт этот выбранный путь с RTT и
счётчиками одним снимком, включая поток обновлений Status. Нельзя соединять
RTT одной версии выбранного пути со счётчиками другой.

## Наблюдения Direct в PeerTransportStatus

Опциональный `direct_attempt` описывает текущую проверку одного пира.
Поля `received_probe_port` и `confirmed_reply_port` содержат фактически
наблюдавшиеся порты. Ноль означает отсутствие соответствующего наблюдения.
Поле `encrypted_exchange` передаёт состояние проверки шифрованного ответа.
Потребитель заменяет снимок целиком при обновлении, смене попытки или пира
и удаляет его по `expires_at`. Путь прикладного трафика задаёт `selected_path`.

## SSH и RDP в приложении Windows

[Локальный API](proto/client/v0/remote_access.proto) обслуживает владельца
активного профиля через защищённый Windows IPC. Служба проверяет SID, профиль,
актуальную сессию Identity и исходную регистрацию. Для нового действия виджет
создаёт стабильный ID попытки и отдельный случайный секрет размером 32 байта.
Служба связывает их с владельцем и хранит только проверочное значение секрета.
Перезапуск виджета или потеря локального канала прекращает доступ к потоку.
Снимок состояния исключает секрет виджета, код TOTP и токены. Повтор того же
Prepare после потери ответа сохраняет исходный срок и назначение.

Варианты в карточке поступают из ListRemoteAccessOptions. PrepareRemoteAccess
возвращает доверенную цель, имя службы и срок. SubmitRemoteAccessCode передаёт
код только в Identity. ActivateRemoteAccess проверяет результат через Coordinator.
После потери подтверждения можно повторить активацию исходной попытки. Идентификатор
сам по себе не предоставляет право на ввод, чтение или управление сеансом.

OpenRemoteAccessStream принимает первым кадром привязку виджета. Служба допускает
только одно присоединение. Пока идёт согласование, виджет отвечает на одноразовые
пробы присутствия каждые 5 секунд. Служба засчитывает одну свежую пробу один раз
и связывает её с challenge Coordinator. Она ограничивает срок локальным временем
выдачи пробы плюс 15 секунд. Утрата IPC или истечение срока отменяет чтение и запись,
очищает очереди и запрашивает закрытие сеанса. Свёрнутый открытый виджет продолжает
передавать heartbeat. Состояние TARGET_LOGIN разрешает обмен байтами SSH или RDP.
Состояние ACTIVE появляется после успешной аутентификации у целевой службы.
Адаптер протокола работает на компьютере оператора в контексте пользователя.
Он сверяет ключ хоста либо сертификат до аутентификации. Закрытый SSH-ключ и
пароль RDP остаются у адаптера. Отдельные поля IPC для их передачи отсутствуют.

[Пиринговый RPC](proto/client/remote/v1/remote_access.proto) доступен только через
разрешённый оверлей. Оба Client предъявляют ключи регистрации в одном соединении
TLS 1.3, сверяют идентичность пира, session_id, stream_id и привязку TLS exporter
у Coordinator. Целевая служба Client открывает одно соединение к локальной службе
по узлу, протоколу и порту действующего разрешения. Пир не задаёт адрес назначения.
После готовности каждый кадр данных содержит от 1 до 65536 байт. Оба направления
соблюдают ограничение буфера и противодавление. Смена Direct/Relay сохраняет
привязку только у прежнего канала. Запоздалый ответ, EOF, ошибка и утрата допуска
прекращают обмен и запрещают повторное открытие по старому сеансу. Получение
запроса Close и подтверждённая остановка различаются в состоянии попытки.


## Передача файлов и папки

Локальный `client.v0.ClientService` предоставляет отправку, просмотр и отмену передач, управление правами папки и работу с её содержимым. Эти методы вызываются владельцем текущего профиля. Запрос пути или ID не наделяет службу правами на файл в ОС. Потерянный ответ сверяется по исходному ID. Подтверждение доставки появляется после проверки и сохранения целого файла на устройстве получателя.

Пиринговый `client.files.v1.FileExchangeService` работает между двумя допущенными экземплярами Client. Каждая операция привязана к паре устройств, ресурсу, действию, версии назначения и сроку. OfferFile отправляет адресату предложение с именем и размером файла. Владелец принимающего профиля выбирает новое место сохранения через AcceptFileTransfer или отклоняет предложение через CancelFileTransfer. После принятия отправитель может начать WriteFile. Повтор предложения возвращает текущее решение. Обмен файлами ограничен 1 ГиБ и потоковыми сообщениями до 64 КиБ данных. Обрыв прерывает запись, исходный файл сохраняется. Предъявление сертификата проверяется по привязке ключа к операции у Coordinator. Клиентские capability объявляются при наличии соответствующей реализации.

## Управляемые настройки устройства

Владелец локального профиля вызывает `ListManagedSettings` для чтения результата применения.
Параметр `refresh` запрашивает повторное чтение доверенного хранилища ОС.
`DevicePolicyObservation` различает пустое назначение, применение, подтверждённое
снятие, конфликт, ожидание, ошибку и неподдерживаемую платформу. Результат содержит
область, время наблюдения и отдельно прочитанную и последнюю применённую редакции.
При ошибке перечитывания клиент сохраняет ранее действовавшее ограничение.
`ManagedSetting` различает отсутствие пользовательского, машинного или аккаунтного
значения и явно заданное `false`. Редакция назначения ОС независима от ревизии
локального снимка службы. Применение на устройстве проверяется отдельно от сборки SDK.

## Пробуждение Direct — кандидат API для 018

`transport.Wake` переносится существующей сигнализацией от узла с большим ID
к узлу с меньшим ID. Получатель начинает обычное согласование Direct как
инициатор после проверки текущего допуска пары, поколений, сети и профиля.
Запрос использует поля привязки `Control`. Идентификатор и nonce запроса
не используются в последующем согласовании, у запроса нет парного ответа.
Поддержка доставки требует опубликованных версий Client API и Coordinator API.

## Общая доска пространства — api/v0.8.0

ListDashboardSpaces, GetDashboardBoard и ReplaceDashboardBoard доступны
текущему OS owner профиля с действующей native session. Список указывает
явно назначенный личный Account. Выбор Account не меняет profile, Network
или намерение соединения. Публичная модель не содержит bearer и grants.

Replace принимает явную ожидаемую ревизию. При конфликте или
неподтверждённом результате UI запрашивает актуальное состояние, а новую
запись делает по явному действию. Нулевое значение сохраняет presence.
Capability DASHBOARD заявляется runtime после реализации. Runtime
авторизация и серверная запись проверяются отдельно от SDK.


## Повторный вход того же пользователя — candidate api/v0.7.0

003/FR-016/022, CMP-CLIENT-003/005/014: `StartSessionLogin` и `GetSessionLogin`
заменяют legacy `RenewSession`/`WaitSessionRenewal` hard cutover. Provider
`user_code`, `BrowserLoginChallenge` и `RenewalResult` удалены; fallback и
поддержки старой пары нет. `GetSession` остаётся read-only и дополнительно
возвращает последнюю сохраняемую `SessionLoginAttempt`, если она есть.

Start принимает `MutationContext`, необязательный `ProfileRef` (пустой — активный
профиль) и canonical lowercase nonzero request UUID, сохранённый caller до
dispatch. Только текущий OS owner зарегистрированного профиля может начать вход;
initial ownership claim запрещён. Один request связан с owner/profile и одной
durable attempt. Точный повтор возвращает её до проверки устаревшей revision,
не создавая новые proof/transaction/deadline; изменённая привязка конфликтует.
Новая команда проходит current instance/revision CAS; до deadline текущей попытки
новый UUID конфликтует. После deadline только отдельное явное действие может
начать fresh login с новым UUID, сохранив прежний unknown результат. Поздний ответ
старого worker не принимается вместо новой попытки. Start не выполняет Enroll
или Connect и не меняет pending SessionRefresh/NodeRenewal.

GetSessionLogin принимает ровно один decoded selector `attempt_id`, `request_id`
или `current=true`. Missing/false current и invalid UUID — InvalidArgument;
отсутствующая попытка — NotFound, чужой OS owner — PermissionDenied.
Protobuf binary oneof сохраняет стандартный last-wins. Query — чистое чтение:
без Store.Update/expiry mutation, worker wake, remote I/O и ownership claim.
После lost reply caller сначала читает исходный request; новый UUID автоматически
не создаётся. GetSession позволяет UI восстановить последнюю попытку после reopen.
Прежние request IDs и публичные результаты сохраняются для exact lookup/replay;
нехватка существующего protected-state budget отвергает новый Start до dispatch,
без eviction прежних результатов или reset регистрации.

Проекция содержит только публичные IDs, phase, metadata, исходные created/deadline,
доверенную HTTPS browser action с server expiry, restriction/reason, poll hint
и `Session` после подтверждённого same-user adoption. Локальный login budget
не более существующих10min; server expiry может его уменьшить, restart/retry
не продлевают. Browser action присутствует только в AWAITING_CONFIRMATION.
PREPARING/UNCERTAIN не являются успехом, SUCCEEDED подтверждает только сессию
того же пользователя. Node credential, enrollment receipt/keys и сетевые права
не меняются этой операцией; успешный Node renewal проверяется отдельно.
UNCERTAIN после deadline может иметь poll=0: это не утверждение remote failure.
Публичный poll hint1..30s, terminal/no further polling —0.

`CAPABILITY_SESSION_LOGIN=18` независима от seamless session renewal. Runtime
объявляет её только после реализации. Go helpers `ValidateStartSessionLoginRequest`
и `ValidateGetSessionLoginRequest` проверяют typed shape, canonical IDs, presence
CAS и unknown fields. Они не подтверждают OS auth, current CAS, durable replay,
доверие URL или same-user authority. Эти проверки обязательны в runtime.

Baseline api/v0.6.0 `72817ee22ba3017643f551a03a85f313ae7621e7`; consumer pin и
runtime build digest не меняются до checked immutable API release. Ни schema,
ни Go/Dart serialization tests не доказывают установленный повторный вход.
Identity/Coordinator contracts не меняются. Истёкший неизвестный Node renewal
не сбрасывается и не получает расширение replay/TTL ради нового входа.

## Current enrollment lookup — candidate api/v0.5.0

003/FR-007/013/018: существующий `GetEnrollmentAttemptRequest.selector`
расширен `bool current = 4`. Только `current=true` означает чтение текущей
попытки заданного профиля; пустой `profile` означает активный профиль.
Возвращается та же безопасная `EnrollmentAttempt`, в том числе terminal/uncertain
outcome, без keys/native grants или новой mutation. Отсутствие попытки — NotFound;
caller обязан быть текущим OS owner, чужой caller — PermissionDenied. Query не
claim installation: initial ownership по-прежнему разрешена только Enroll/CreateProfile.
`current=false` и отсутствие decoded selector означают InvalidArgument.

Ровно один selector относится к decoded typed oneof/object. Для нескольких
selector fields в binary wire применяется стандартный Protobuf last-wins;
strict raw-wire rejection или custom codec не вводятся. Runtime обязан независимо
проверить OS owner/profile, false/missing selector и отсутствие side effects.
API descriptor/serialization tests не доказывают эту runtime авторизацию.

Именно `current` — чистый snapshot: без Store.Update/expiry mutation, worker
wake, remote I/O или claim. Existing lookup по request_id/attempt_id сохраняет
свою прежнюю семантику; его reconciliation нельзя автоматически перенести на
новую current-ветку. Это обязательная проверка при runtime adoption.

`EnrollmentAttempt.mode = 18` и `hostname = 19` возвращают неизменные исходные
значения Enroll в owner-only projection. После current read CLI может при
необходимости повторить исходный Enroll с теми же request_id/mode/hostname,
не угадывая workstation и не читая private store/journal. Это read-only данные,
не новый способ изменения режима/имени. Unspecified/unsupported mode или пустое
hostname в новой projection запрещают up recovery с явной ошибкой, без fallback
к предположенным значениям или создания нового request_id. Runtime обязан
сохранять exact retry binding; Go/Dart serialization этого enforcement не доказывает.

Это позволяет новой CLI консоли после потерянного Enroll ACK найти исходную
daemon attempt без собственного file journal и повторного Enroll с новым UUID.
Client использует native login EndlessNet/Identity и не знает выбранный провайдер;
упоминание обязательного VK удалено из Enroll schema comments.

Baseline — опубликованный API4 `c1872645fd91dc8a48cf98f2b843b46b82a1a285`.
Go/Dart SDK, `client.binpb`, `generated.sha256` и профиль в `toolchain.json`
перегенерированы локальными pinned tools; поля request_id/attempt_id сохранены.
Consumer handler/CLI, runtime pins и build digest не меняются до публикации
immutable API0.5.0 и явной adoption; соседний api checkout не заменяет published pin.


## Дополнение007 — transport profile SDK и IPC, api/v0.4.0

Пакет `transport` владеет декларативными Profile/Capabilities/Control v1 и
[формальной JSON schema](transport/schemas/transport.schema.json). Profile не
содержит endpoints, grant, script/raw UAPI/CPS или криптографического кода.
Принимаются встроенные `wireguard/1` и `amneziawg/3.1`; новые обязательные
возможности требуют обновления binary. Prelude содержит только literal bytes
и bounded CSPRNG counts с задержкой внутри исходного probe budget. AWG fields —
whitelist headers/padding/header protection/content padding/flags. Таймеры
жизни криптографических ключей сохраняют defaults закреплённого движка.

DecodeProfile/DecodeCapabilities/DecodeControl отвергают duplicate/unknown/
case-alias/null/missing fields, некорректную base64 и выход за bounds до исполнения.
CanonicalProfile/ProfileDigest связывают все параметры, ID/revision и порядок
prelude, сохраняя uint64 без float. ValidateProfiles ограничивает ≤8 профилей
на peer и уникальность IDs. Дополнительные условия Go SDK сверх JSON shape:
непересекающиеся header ranges, порядок min/max, суммарные задержки/байты,
лексикографическая роль proposer, различные identities и точное отражение
bindings в MatchesReply. Это не проверка подписи, текущих прав, replay или пути.

Profile≤64KiB; до16 prelude datagrams≤1200B; sum delays≤3000ms.
Весь probe candidate ограничивается2MiB/cycle в runtime, включая crypto
handshake и ответы; этот счётчик не заменяется одной лишь валидацией профиля.
HeaderProtectionKey и literal templates — protected material, не UI/diagnostics.
Получивший профиль обязан проверить текущую signed pair-bound Coordinator map.

IPC Status.peer_transports и Peer.transport содержат только безопасную
PeerTransportStatus: фактический путь, engine/protocol, profile ID/revision,
search state и finite reason key. Relay+SEARCHING не означает Disconnected;
ни handshake, ни selected transport не доказывают успех приложения. Private
profile parameters/key/nonce/network fingerprint в IPC не экспортируются.

Go/Dart SDK/descriptor сгенерированы pinned pipeline в двух идентичных проходах.
Для adoption требуются успешный main CI, API release и exact published fetch.
Root runtime закрепляет новый SDK отдельной зависимой поставкой; наличие
контракта не подтверждает runtime adoption. Consumer не использует local
replace/GOWORK/копию DTO.

## Контракт006 — удалённый отзыв, api/v0.3.0

`ListNodeRevocationTargets`, `RevokeNodeAccess`, `GetNodeRevocation` доступны только
существующему IPC owner. Список ограничен Network активного профиля; display name
не заменяет Account/Network/Node и Network revision. UI сохраняет command UUID
до вызова; Client обязан сохранить исходную caller/target привязку до dispatch.
Повтор и reopen используют тот же command, изменение входа конфликтует.

`NodeRevocationResult` различает unknown и accepted. Исходные accepted_at,
enforce_by и committed revision присутствуют только при подтверждённом receipt.
Срок — 300 секунд от авторитетного принятия; явный отзыв применяется сразу.
Истечение срока не доказывает остановку трафика. Источника traffic evidence
в MVP006 нет; IPC не экспортирует подтверждённую локальную очистку, credentials
или private keys. DTO/serialization tests не подтверждают OS caller authority,
серверный commit или сетевой результат. Consumers ждут published exact ref.

## Формальный контракт 003 — api/v0.2.0

Enroll теперь принимает сохраняемый request UUID и возвращает EnrollmentAttempt.
Добавлены GetEnrollmentAttempt/ListEnrollmentTargets/SelectEnrollmentTarget/
CancelEnrollmentAttempt; WaitBrowserEnrollment и прежний EnrollmentResult удалены
hard cutover. Provider user_code остаётся только в отдельном renewal-контракте,
который не входит в 003. Схемы, Go gRPC/Connect и Dart SDK сгенерированы локально;
новая поверхность содержит 42 RPC. Новый attempt различает phase/certainty,
выбор контекста, сроки и публичный browser action без grants/private material.
Current schema/descriptor digest обязателен для IPC pair; целевой выпуск нового API — api/v0.2.0.
Consumer Client UI сохраняет прежний published pin; local/path replace не вводится.
Ниже сохранён baseline 001; прежнее direct-result описание не задаёт форму Enroll 003.

## Новая MVP-линейка v0

До отдельно объявленного стабильного major новой линейки обратная совместимость
НЕ поддерживается, включая patch. Все изменения — hard cutover без shims,
dual API и fallback ради прошлых версий. Данные сохраняются прямыми миграциями.
API выпускается независимо от runtime обычным тегом `api/v0.MINOR.PATCH`;
consumer закрепляет точную опубликованную версию без first-party local `replace`
и обхода через GOWORK. Wire package identifiers не задают SemVer модуля.
Короткий CI включает unit/static checks, без integration/E2E и Buf breaking.
Исторические сравнения ниже — provenance, а не обязательство совместимости.

Producer — Client, RB-client. Этот README и исходные схемы описывают контракт
самостоятельного API; соседний checkout workspace не требуется.
Это самостоятельный `github.com/endless-net/client/api` Go-модуль и
producer-owned Dart-пакет [dart/](dart/). Бизнес handlers, OS adapter и runtime
в модуль не включены. Тестовые handlers существуют только в `_test.go`.

## Схема и версии

Исходники: [proto/client/v0/](proto/client/v0/). Исторический источник —
[7f80d7c4ee4419349c1922346ff0a61b834a9fe0](https://github.com/endless-net/client/tree/7f80d7c4ee4419349c1922346ff0a61b834a9fe0/proto/client/v0).
Сохраняются package `client.v0`, номера полей и direct-result draft этого
revision. Новый Go import — `github.com/endless-net/client/api/client/v0`;
Connect bindings — `client/v0/clientv0connect`, gRPC bindings — `client/v0`.
Dart import — `package:endlessnet_client_api/client_api.dart`, Git package
path `api/dart`. Генерация и schemas всегда находятся у Client, не UI.

Базовая контрактная версия новой API-линии — `api/v0.1.0`. API tags независимы
от IPC v0 и версии runtime; выпуск выполняет цикл 002 после CI. Предыдущей
поддерживаемой опубликованной `api/` baseline нет; release breaking check
первого выпуска явно не имеет такой базы. [migration.json](migration.json)
фиксирует отдельное сравнение с историей: 4 изменения Go package против
последней схемы и 103 findings против accepted v0 descriptor. Старые generated
bindings содержали generic operations; candidate direct results нельзя объявлять
их совместимым обновлением. EDGE-Q01 требует явного решения о cutover.
Нормализация import path подтверждает сохранение остальных последних wire
shapes, но не отменяет эти breaking findings.

## Локальная генерация

Exact pins и provenance: [toolchain.json](toolchain.json), включая dependency
lock локального Dart generator. Buf и plugins устанавливаются стандартными
механизмами вне репозитория; BSR и remote plugins не используются. Минимальный
Go — 1.26.0 из реальных runtime dependencies, без копирования исторического Go1.27.
Generator запускается только Dart 3.13.5; его tooling package требует SDK
`>=3.13.0 <4.0.0` из-за закреплённого dependency graph. Ограничение runtime
Dart-пакета `>=3.8.0 <4.0.0` задаётся отдельно и не обещает generation на Dart3.8.

Из этого каталога после установки Buf1.50.0, protoc-gen-go1.36.10,
protoc-gen-go-grpc1.5.1 и protoc-gen-connect-go1.19.1:

```bash
(cd tooling/dart && dart pub get --enforce-lockfile)
buf format --diff --exit-code
buf build
buf lint
buf generate
buf build --as-file-descriptor-set -o client.binpb
goimports -w .
(cd dart && dart pub get --enforce-lockfile && dart analyze --fatal-infos)
go build ./...
go vet ./...
go test -short ./...
```

Goimports pipeline использует exact `v0.48.0`. Для проверки воспроизводимости
повторяются `buf generate`, descriptor build и goimports; сравниваются SHA256
всех `.pb.go`, `_grpc.pb.go`, `.connect.go`, Dart `src/gen/` и `client.binpb`.
Lockfiles — входы, а не обновляемые при каждой генерации зависимости.

## Transport и conformance

Выбран gRPC wire over HTTP/2. SDK содержит Go grpc и Connect generated bindings;
проверенная server pair — Connect1.19.1 gRPC handler с grpc-Go1.83.2 и Dart grpc5.1
clients. Это соответствует историческому `connect.WithGRPC()` Client adapter.
Desktop production использует OS-authenticated Unix socket/Windows pipe,
проверяя UID/SID и caller role. Test fixture не осуществляет OS-authorization.
Windows wire smoke использует случайный loopback port только внутри теста;
Unix branch использует временный local socket. Публичный TCP listener runtime
этим не разрешается. Mobile bridge и peer-auth acceptance каждой ОС — отдельные
runtime gates.

```bash
(cd dart && dart run test/transport_smoke.dart)
ENDLESSNET_DART_SMOKE=1 go test -count=1 -run TestGoDartLocalGRPC -v ./client/v0
```

`ENDLESSNET_DART_BINARY` позволяет задать настоящий исполняемый Dart (например,
`dart.exe` вместо Windows batch launcher). Без `ENDLESSNET_DART_SMOKE=1` Go
тест явно skipped: обычный Go test не утверждает Dart transport pass.

Smoke проверяет реальный Protobuf cross-language vector, exact descriptor digest
bootstrap, generated grpc-Go unary client, Dart unary, typed Failure detail и
stream snapshot/order. Fixture сначала подтверждает inbound `ctx.Deadline`,
затем дожидается реального истечения короткого server context с
`context.DeadlineExceeded`, пока более длинный caller context ещё действует.
Dart принимает только полученный server outcome с точным fixture marker;
собственный таймер клиента не может подтвердить этот случай. Explicit stream
cancel подтверждается отдельным `GetRuntimeInfo` probe по test-only metadata
до закрытия канала и до stream timeout. Эти metadata не входят в production IPC.
Serialization tests также проверяют explicit false/absence,
malformed wire, unknown bytes preservation, 42 access annotations и отсутствие
private-key export fields. Это не доказывает runtime validation и domain authorization.

Успешный opt-in тест печатает `CONFORMANCE_PASS` с подтверждениями
`deadline_forwarded=true server_expired=true cancellation_ack=true`.
`ENDLESSNET_CONFORMANCE_MUTATION` предназначен только для тестового fixture:

| Значение | Изменение теста | Требуемый отрицательный результат |
| --- | --- | --- |
| `drop-timeout` | Перед handler удаляется `Grpc-Timeout` | nonzero exit и `CONFORMANCE_MISSING_DEADLINE` |
| `omit-cancel` | Dart пропускает explicit cancel | nonzero exit и `CONFORMANCE_CANCEL_NOT_OBSERVED` |

```bash
ENDLESSNET_DART_SMOKE=1 ENDLESSNET_CONFORMANCE_MUTATION=drop-timeout go test -count=1 -run TestGoDartLocalGRPC -v ./client/v0
ENDLESSNET_DART_SMOKE=1 ENDLESSNET_CONFORMANCE_MUTATION=omit-cancel go test -count=1 -run TestGoDartLocalGRPC -v ./client/v0
```

Обе mutation-команды обязаны завершиться ошибкой с указанным marker. Ошибка
компиляции или подготовки dependencies без marker не является пойманной mutation.

Неподдержанная в проведённом эксперименте pair: generic grpc-Go1.76/1.83.2 server
с Dart grpc5.1/http2 2.3.1 при server deadline может вернуть HTTP2 RST CANCEL,
который Dart раскрывает как UNKNOWN вместо DeadlineExceeded. Primary mechanism:
grpc-Go `internal/transport/http2_server.go` deadline timer `closeStream` и
Dart `lib/src/client/call.dart` error mapping. Проверка не заменена synthetic
успехом: supported fixture использует выбранный выше Connect handler. Изменение
server implementation требует повторить actual expiration тест, не ослабляя assertion.

## Потребление Flutter

Для UI dependency использовать Git URL `https://github.com/endless-net/client.git`,
exact immutable tag `api/v0.1.0` и package path `api/dart` после успешного tag pipeline
002. До появления тега не подменять этот pin соседним checkout или fixture revision.
Локальная приёмка создаёт отдельный временный Git candidate repository,
фиксирует его exact revision и импортирует Dart SDK минимальным Flutter consumer.
Этот fixture revision не является producer commit, remote pin или release.
Flutter import не доказывает production UI adoption или мобильную реализацию.

Dependency security gate: `golang.org/x/net` закреплён на `v0.60.0` после
findings GO-2026-6617/6612/6611/6603 в `v0.58.0`. Транзитивные
`x/sys v0.48.0` и `x/text v0.42.0` и minimum Go1.26 согласованы в go.mod.
Повторные результаты обязательного vulnerability scan фиксируются workspace.

## Первое устройство003 — api/v0.6.0 candidate

FR-023/SC-015: SERVICE_STATE_LOCAL_READY=12 и CONNECTION_PHASE_LOCAL_READY=5
означают доказанную готовность локального туннеля при нуле peers в свежей
авторизованной карте. ControlState READY, положительная map_revision и собственный
overlay address относятся к текущему состоянию. Перед выдачей этих значений runtime
проверяет actual owned adapter/MTU/address/WFP, engine/listener и current lease.
Одного desired intent, ACK, cached map, регистрации или пустого списка discovery
недостаточно. PeerCount должен быть0 именно в проверенной self-only карте.

Up может успешно завершить локальную подготовку с текстом «туннель готов, других
устройств нет». Это не CONNECTION_PHASE_CONNECTED и не подтверждение peer traffic.
При наличии peers CONNECTED по-прежнему требует действующего разрешения и
аутентифицированного пути. Offline/revoke/cleanup не сохраняют ложную local-ready
готовность. Down/restart подчиняются прежним ownership/intent/current-state guards.
Новых RPC, credentials, UI и выбора сети нет. Результат только typed state; runtime
adoption/installed acceptance выполняются после producer publication и exact pins.


## Назначение native login и recovery identity — candidate api/v0.24.0

003/FR-046/SC-020,007/FR-057,CMP-CLIENT-033: StartSessionLoginRequest.purpose
обязателен. USER_SESSION требует зарегистрированный профиль и original same-user.
IDENTITY_RECOVERY требует existing protected identity-migration capsule; она может
содержать legacy awaiting/uncertain enrollment без подтверждённого Node. Текущий
OS owner начинает отдельный native consent, initial ownership claim запрещён.
Temporary recovery actor не становится original profile human. Recovery SUCCEEDED
подтверждает только native consent для восстановления и не назначает Node,
enrollment receipt, map, traffic/file grant или успешный credential renewal.

Request UUID неизменно связывается с owner/profile/purpose. Changed-purpose retry
конфликтует; exact retry возвращает прежнюю попытку до stale-CAS rejection и не
создаёт новые proof/transaction/deadline. SessionLoginAttempt.purpose присутствует
во всех phases и retained public receipts, включая UNCERTAIN. Unknown/UNSPECIFIED
purpose не принимается; implicit same-user defaults и старые callers не
поддерживаются. GetSession/GetSessionLogin остаются read-only snapshots, без
wake/remote I/O/claim. Public purpose не раскрывает actor ID, private keys,
original migration data, request bytes, session/renewal bearers или poll proofs.

Только для IDENTITY_RECOVERY при всё ещё pending migration отдельный явный Start
может заменить known terminal login до прежнего deadline с сохранением прежнего
результата. Nonterminal/unknown consent не заменяется этим правилом. USER_SESSION
сохраняет прежние deadline/replay bounds. Автоматический новый UUID и silent reset
запрещены. Local login budget остаётся10min, server expiry может его сократить.

Новые wire поля: StartSessionLoginRequest.purpose=4, SessionLoginAttempt.purpose=12;
SessionLoginPurpose: USER_SESSION=1, IDENTITY_RECOVERY=2. Go helper проверяет shape
и known purpose; eligibility/OS owner/CAS/durability и серверные Node/Network owner
checks остаются за runtime. Go/Dart shared vectors различают2001/2002 в хвосте
Start и6002 в public recovery attempt. Это serialization/unit evidence, не
подтверждение remote human authority или установленной миграции.

Раздел уточняет историческое same-user-only описание candidate api/v0.7.0 выше.
Новые runtime/consumer pins следуют только после checked immutable API release;
production, installed Client и ключи этим API не переключаются.
