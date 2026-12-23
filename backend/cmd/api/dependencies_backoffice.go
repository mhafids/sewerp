package main

import (
	auditctl "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	audituc "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/usecases"
	notifctl "github.com/hikuga/sewerp/backend/internal/modules/notifications/controller"
	notifrepo "github.com/hikuga/sewerp/backend/internal/modules/notifications/repositories"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	repctl "github.com/hikuga/sewerp/backend/internal/modules/reporting/controller"
	reprepo "github.com/hikuga/sewerp/backend/internal/modules/reporting/repositories"
	repuc "github.com/hikuga/sewerp/backend/internal/modules/reporting/usecases"
)

// buildNotifications wires the notification usecase and controller. It runs
// before the other groups because ordering and billing both emit notifications.
func (d *dependencies) buildNotifications() {
	notifRepo := notifrepo.NewNotificationRepository(d.db)
	d.notificationUC = notifuc.NewNotificationUsecase(notifRepo)
	d.notifications = notifctl.NewNotificationController(d.notificationUC, d.validator)
}

// buildBackoffice wires back-office features: audit logs and reporting.
func (d *dependencies) buildBackoffice() {
	auditRepo := auditrepo.NewAuditLogRepository(d.db)
	auditUC := audituc.NewAuditLogUsecase(auditRepo, d.envelope)
	d.auditLogs = auditctl.NewAuditLogController(auditUC, d.validator)

	repRepo := reprepo.NewReportingRepository(d.db)
	repUC := repuc.NewReportingUsecase(repRepo)
	d.reporting = repctl.NewReportingController(repUC)
}
