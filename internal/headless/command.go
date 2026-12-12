// Package headless provides unprivileged console control of the local daemon.
// It never opens the protected store or performs network/OS effects itself.
package headless

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Service is the published subset needed by the independent console foundation.
// Enrollment is enabled only after the signed bootstrap/default-target gates.
type Service interface {
	GetStatus(context.Context, *clientv0.GetStatusRequest, ...grpc.CallOption) (*clientv0.GetStatusResponse, error)
	Disconnect(context.Context, *clientv0.DisconnectRequest, ...grpc.CallOption) (*clientv0.DisconnectResponse, error)
}

var ErrPrerequisite = errors.New("подключение ещё не готово: требуются подписанный bootstrap сервера и серверное назначение дефолтной сети")

// Run has a finite deadline and performs no blind mutation retries. A successful
// Disconnect RPC alone is not evidence of a disconnected tunnel.
func Run(ctx context.Context, service Service, command string, out io.Writer) error {
	if service == nil || out == nil {
		return errors.New("локальная служба недоступна")
	}
	if command != "status" && command != "down" && command != "up" {
		return errors.New("команда должна быть up, status или down")
	}
	budget := 30 * time.Second
	if command == "up" {
		budget = 22 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	response, err := readStatus(ctx, service)
	if err != nil {
		return publicError(err)
	}
	snapshot := response.GetStatus()
	if snapshot == nil || snapshot.Metadata == nil || snapshot.Metadata.InstanceId == "" {
		return errors.New("служба вернула неполное состояние")
	}
	if command == "up" {
		up, ok := service.(UpService)
		if !ok {
			return ErrPrerequisite
		}
		return runUp(ctx, up, snapshot, out)
	}
	if command == "status" {
		return writeStatus(out, snapshot)
	}
	if snapshot.ActiveProfileId == "" && (snapshot.ServiceState != clientv0.ServiceState_SERVICE_STATE_NEEDS_ENROLLMENT || snapshot.ControlState != clientv0.ControlState_CONTROL_STATE_NOT_REGISTERED) {
		return errors.New("нет прав управлять этой установкой Client")
	}
	if snapshot.ConnectionPhase == clientv0.ConnectionPhase_CONNECTION_PHASE_DISCONNECTED && snapshot.GetIntent().GetDesiredState() != clientv0.DesiredState_DESIRED_STATE_CONNECTED {
		return writeStatus(out, snapshot)
	}
	if snapshot.ActiveProfileId == "" {
		return errors.New("невозможно отключить соединение: активный профиль неизвестен")
	}
	_, err = service.Disconnect(ctx, &clientv0.DisconnectRequest{
		Mutation: &clientv0.MutationContext{ExpectedInstanceId: snapshot.Metadata.InstanceId, ExpectedRevision: snapshot.Metadata.Revision},
		Profile:  &clientv0.ProfileRef{ProfileId: snapshot.ActiveProfileId},
	})
	if err != nil {
		return publicError(err)
	}
	response, err = service.GetStatus(ctx, &clientv0.GetStatusRequest{})
	if err != nil {
		return publicError(err)
	}
	after := response.GetStatus()
	if after == nil || after.Metadata == nil || after.Metadata.InstanceId != snapshot.Metadata.InstanceId || after.ActiveProfileId != snapshot.ActiveProfileId || after.Metadata.Revision < snapshot.Metadata.Revision || after.ConnectionPhase != clientv0.ConnectionPhase_CONNECTION_PHASE_DISCONNECTED || after.GetIntent().GetDesiredState() == clientv0.DesiredState_DESIRED_STATE_CONNECTED {
		return errors.New("отключение пока не подтверждено; проверьте endlessnet status")
	}
	return writeStatus(out, after)
}

func readStatus(ctx context.Context, service Service) (*clientv0.GetStatusResponse, error) {
	call, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return service.GetStatus(call, &clientv0.GetStatusRequest{})
}

func writeStatus(out io.Writer, s *clientv0.Status) error {
	// Deliberately expose only typed, public state. Do not print raw RPC messages,
	// diagnostics, session fields, arbitrary server text or private configuration.
	_, err := fmt.Fprintf(out, "Служба: %s\nРегистрация: %s\nСоединение: %s\n", s.ServiceState, s.ControlState, s.ConnectionPhase)
	if err != nil {
		return err
	}
	if s.ServiceState == clientv0.ServiceState_SERVICE_STATE_LOCAL_READY && s.ConnectionPhase == clientv0.ConnectionPhase_CONNECTION_PHASE_LOCAL_READY {
		if _, err := fmt.Fprintln(out, "Туннель готов, других устройств нет."); err != nil {
			return err
		}
	}
	for _, failure := range s.Failures {
		message := failureMessage(failure.GetReasonKey())
		if _, err := fmt.Fprintln(out, "Причина: "+message); err != nil {
			return err
		}
	}
	return nil
}

func failureMessage(reason string) string {
	switch reason {
	case "client.connection.refresh_state":
		return "При обновлении карты сети не удалось прочитать или сохранить состояние подключения. Туннель остановлен."
	case "client.connection.refresh_authorization":
		return "При обновлении карты сети не удалось подтвердить разрешение на применение карты. Туннель остановлен."
	case "client.connection.refresh_address":
		return "При обновлении карты сети не удалось подготовить или проверить IP-адрес туннеля. Туннель остановлен."
	case "client.connection.refresh_routes":
		return "При обновлении карты сети не удалось обновить маршруты Windows. Туннель остановлен."
	case "client.connection.refresh_filters":
		return "При обновлении карты сети не удалось обновить правила сетевой фильтрации Windows. Туннель остановлен."
	case "client.connection.refresh_paths":
		return "При обновлении карты сети не удалось применить пути к другим устройствам. Туннель остановлен."
	case "client.connection.refresh_dns":
		return "При обновлении карты сети не удалось применить настройки DNS. Туннель остановлен."
	case "client.connection.refresh_context":
		return "При обновлении карты сети не удалось начать применение карты сети. Туннель остановлен."
	case "client.connection.session_create_failed":
		return "Служба не смогла создать локальный сеанс туннеля."
	case "client.connection.session_connect_failed":
		return "Сеанс создан, но служба не смогла завершить настройку туннеля."
	case "client.connection.session_interrupted":
		return "После подключения рабочий цикл туннеля завершился с ошибкой."
	case "client.connection.endpoint_announcement_failed":
		return "Не удалось завершить публикацию сетевого адреса устройства."
	case "client.connection.map_revision_rollback":
		return "Получена карта с ревизией ниже уже подтверждённой."
	case "client.connection.map_issue_time_rollback":
		return "Время выпуска полученной карты раньше времени выпуска уже подтверждённой карты."
	case "client.connection.map_content_conflict":
		return "Для одной ревизии и времени выпуска получены карты с разным содержимым."
	case "client.connection.control_conflict":
		return "Сервер управления отклонил запрос из-за конфликта состояния (ABORTED)."
	case "client.connection.map_queue_full":
		return "Очередь карт сети заполнена. Служба остановила туннель, чтобы не пропустить смену сетевого состояния."
	case "client.connection.state_capacity":
		return "Достигнут предел размера локального состояния клиента."
	case "client.connection.state_unavailable":
		return "Локальное состояние клиента отсутствует, повреждено или недоступно для чтения."
	case "client.connection.state_write_unconfirmed":
		return "Служба не смогла подтвердить запись локального состояния клиента."
	case "client.connection.dns_unsupported":
		return "Эта версия службы не поддерживает назначенные настройки DNS."

	case "client.connection.dns_assignment_invalid":
		return "В назначении DNS есть ошибка. Проверьте настройки DNS этой сети."

	case "client.registration.access_denied":
		return "Сервер отказал в доступе при регистрации устройства. Проверьте права у администратора пространства."

	case "client.registration.request_rejected":
		return "Сервер отклонил последний запрос регистрации устройства. Автоматические повторы остановлены."

	case "client.enrollment.outcome_unknown":
		return "Служба ожидает подтверждения исходной регистрации."

	case "client.server_identity.confirmation_required", "client.server_identity.changed":
		return "Для регистрации администратору устройства нужно подтвердить подлинность сервера."

	case "client.server_identity.unavailable":
		return "Служба пока не смогла проверить подлинность сервера."

	case "client.connection.apply_failed":
		return "Не удалось настроить сетевой туннель Windows. Вход уже подтверждён; повторная авторизация не требуется."
	case "client.connection.cleanup_unconfirmed":
		return "Очистка сетевых ресурсов не подтверждена. Требуется проверка администратором устройства."
	case "client.connection.path_unconfirmed":
		return "Сетевой путь к другим устройствам пока не подтверждён."
	case "client.connection.permission_required":
		return "Службе не хватает прав для настройки сети. Обратитесь к администратору устройства."
	case "client.connection.resource_conflict":
		return "Обнаружен конфликт сетевых ресурсов. Обратитесь к администратору устройства."
	case "client.connection.credential_rejected":
		return "Не удалось проверить учётные данные устройства."
	case "client.connection.credential_expired":
		return "Срок действия учётных данных устройства истёк."
	case "client.connection.login_required":
		return "Для обновления подключения требуется снова войти в EndlessNet."
	case "client.connection.registration_revoked":
		return "Регистрация устройства отозвана администратором."
	case "client.connection.retry_scheduled":
		return "Запланирована новая попытка подключения."
	case "client.connection.deadline":
		return "Истекло время ожидания подключения."
	case "client.connection.clock_unsafe":
		return "Не удалось подтвердить корректность времени устройства."
	case "client.connection.access_denied":
		return "Подключение запрещено действующей политикой доступа."
	case "client.connection.trust_required":
		return "Не удалось проверить доверие к серверу."
	case "client.connection.protocol_rejected":
		return "Сервер управления сообщил об ошибке протокола или конфигурации."
	case "client.registration.quota_exhausted":
		return "Квота устройств исчерпана. После освобождения места начните новую регистрацию."
	case "client.connection.map_rejected":
		return "Карта сети отклонена при проверке."
	case "client.connection.configuration_invalid":
		return "Конфигурация подключения на устройстве некорректна."
	case "client.connection.checkpoint_unavailable":
		return "Не удалось подтвердить сохранение или чтение доверенной версии bootstrap на устройстве."
	case "client.connection.endpoint_refresh_unconfirmed":
		return "Сервер не подтвердил обновление сетевого адреса устройства."
	default:
		return "Соединение не готово. Проверьте состояние службы и сервера."
	}
}

func publicError(err error) error {
	if errors.Is(err, context.Canceled) {
		return errors.New("ожидание отменено; состояние службы проверьте командой endlessnet status")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("истекло время ожидания; результат проверьте командой endlessnet status")
	}
	switch status.Code(err) {
	case codes.PermissionDenied, codes.Unauthenticated:
		return errors.New("нет прав управлять этой установкой Client")
	case codes.Aborted, codes.FailedPrecondition:
		return errors.New("состояние службы изменилось; проверьте endlessnet status перед повтором")
	case codes.Canceled:
		return errors.New("ожидание отменено; состояние службы проверьте командой endlessnet status")
	case codes.DeadlineExceeded:
		return errors.New("истекло время ожидания; результат проверьте командой endlessnet status")
	default:
		return errors.New("не удалось получить подтверждённый результат от службы Client")
	}
}
