package notifier

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/ports"
	"go.uber.org/zap"
)

type Config struct {
	Host      string
	Port      int
	User      string
	Password  string
	FromEmail string
	FromName  string
	UseTLS    bool
}

func (c Config) Enabled() bool {
	return c.Host != "" && c.Port > 0 && c.FromEmail != ""
}

// New devolve a melhor implementação disponível: SMTP se configurado,
// senão um logger que escreve a mensagem em stdout.
func New(cfg Config, logger *zap.Logger) ports.Notifier {
	if cfg.Enabled() {
		logger.Info("notifier: usando SMTP",
			zap.String("host", cfg.Host),
			zap.Int("port", cfg.Port),
		)
		return &smtpNotifier{cfg: cfg, logger: logger}
	}
	logger.Warn("notifier: SMTP não configurado, usando fallback em log (apenas dev)")
	return &logNotifier{logger: logger}
}

// ----------------------------------------------------------------------
// log fallback
// ----------------------------------------------------------------------

type logNotifier struct {
	logger *zap.Logger
}

func (n *logNotifier) SendLoginCode(_ context.Context, in ports.LoginCodeMessage) error {
	n.logger.Info("[DEV] Login OTP",
		zap.String("to", in.ToEmail),
		zap.String("code", in.Code),
		zap.String("expires_in", in.ExpiresIn),
	)
	return nil
}

func (n *logNotifier) SendPasswordReset(_ context.Context, in ports.PasswordResetMessage) error {
	n.logger.Info("[DEV] Password reset OTP",
		zap.String("to", in.ToEmail),
		zap.String("code", in.Code),
		zap.String("expires_in", in.ExpiresIn),
	)
	return nil
}

func (n *logNotifier) SendInvitation(_ context.Context, in ports.InvitationMessage) error {
	n.logger.Info("[DEV] Invitation OTP",
		zap.String("to", in.ToEmail),
		zap.String("academy", in.AcademyName),
		zap.String("target_type", in.TargetType),
		zap.String("code", in.Code),
		zap.String("expires_in", in.ExpiresIn),
	)
	return nil
}

// ----------------------------------------------------------------------
// SMTP
// ----------------------------------------------------------------------

type smtpNotifier struct {
	cfg    Config
	logger *zap.Logger
}

func (n *smtpNotifier) SendLoginCode(_ context.Context, in ports.LoginCodeMessage) error {
	subject := "Cladflow — Código de acesso"
	body := loginCodeTemplate(in)
	if err := n.send(in.ToEmail, in.ToName, subject, body); err != nil {
		n.logger.Error("smtp: send login code failed",
			zap.String("to", in.ToEmail),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func (n *smtpNotifier) SendPasswordReset(_ context.Context, in ports.PasswordResetMessage) error {
	subject := "Cladflow — Recuperação de palavra-passe"
	body := passwordResetTemplate(in)
	if err := n.send(in.ToEmail, in.ToName, subject, body); err != nil {
		n.logger.Error("smtp: send password reset failed",
			zap.String("to", in.ToEmail),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func (n *smtpNotifier) SendInvitation(_ context.Context, in ports.InvitationMessage) error {
	subject := "Cladflow — Convite para a academia"
	body := invitationTemplate(in)
	if err := n.send(in.ToEmail, in.ToName, subject, body); err != nil {
		n.logger.Error("smtp: send invitation failed",
			zap.String("to", in.ToEmail),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func (n *smtpNotifier) send(toEmail, toName, subject, htmlBody string) error {
	from := n.cfg.FromEmail
	fromHeader := from
	if n.cfg.FromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", n.cfg.FromName, from)
	}
	to := toEmail
	if toName != "" {
		to = fmt.Sprintf("%s <%s>", toName, toEmail)
	}

	headers := []string{
		"From: " + fromHeader,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=\"UTF-8\"",
	}
	msg := strings.Join(headers, "\r\n") + "\r\n\r\n" + htmlBody

	addr := fmt.Sprintf("%s:%d", n.cfg.Host, n.cfg.Port)
	var auth smtp.Auth
	if n.cfg.User != "" {
		auth = smtp.PlainAuth("", n.cfg.User, n.cfg.Password, n.cfg.Host)
	}
	return smtp.SendMail(addr, auth, from, []string{toEmail}, []byte(msg))
}

// ----------------------------------------------------------------------
// templates
// ----------------------------------------------------------------------

func loginCodeTemplate(in ports.LoginCodeMessage) string {
	greeting := "Olá"
	if in.ToName != "" {
		greeting = "Olá, " + in.ToName
	}
	return fmt.Sprintf(`
<!doctype html>
<html lang="pt">
<head><meta charset="utf-8"></head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background:#f5f5f5; padding:24px;">
  <div style="max-width:480px; margin:0 auto; background:#fff; border-radius:16px; padding:32px; border:1px solid #e5e5e5;">
    <h2 style="margin:0 0 16px; color:#111;">%s</h2>
    <p style="margin:0 0 24px; color:#444; line-height:1.5;">
      Use o código abaixo para concluir o seu acesso ao Cladflow.
      O código expira em %s.
    </p>
    <div style="font-size:32px; font-weight:700; letter-spacing:8px; text-align:center; padding:16px; background:#f5f5f5; border-radius:12px; color:#111;">
      %s
    </div>
    <p style="margin:24px 0 0; color:#888; font-size:13px; line-height:1.5;">
      Se não foi você quem pediu este código, ignore este email.
    </p>
  </div>
</body>
</html>`, greeting, in.ExpiresIn, in.Code)
}

func passwordResetTemplate(in ports.PasswordResetMessage) string {
	greeting := "Olá"
	if in.ToName != "" {
		greeting = "Olá, " + in.ToName
	}
	return fmt.Sprintf(`
<!doctype html>
<html lang="pt">
<head><meta charset="utf-8"></head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background:#f5f5f5; padding:24px;">
  <div style="max-width:480px; margin:0 auto; background:#fff; border-radius:16px; padding:32px; border:1px solid #e5e5e5;">
    <h2 style="margin:0 0 16px; color:#111;">%s</h2>
    <p style="margin:0 0 24px; color:#444; line-height:1.5;">
      Recebemos um pedido para recuperar a sua palavra-passe.
      Use o código abaixo no Cladflow para definir uma nova.
      O código expira em %s.
    </p>
    <div style="font-size:32px; font-weight:700; letter-spacing:8px; text-align:center; padding:16px; background:#f5f5f5; border-radius:12px; color:#111;">
      %s
    </div>
    <p style="margin:24px 0 0; color:#888; font-size:13px; line-height:1.5;">
      Se não foi você quem pediu, ignore este email — a sua palavra-passe atual continua válida.
    </p>
  </div>
</body>
</html>`, greeting, in.ExpiresIn, in.Code)
}

func invitationTemplate(in ports.InvitationMessage) string {
	greeting := "Olá"
	if in.ToName != "" {
		greeting = "Olá, " + in.ToName
	}
	academyName := "a sua academia"
	if in.AcademyName != "" {
		academyName = in.AcademyName
	}
	return fmt.Sprintf(`
<!doctype html>
<html lang="pt">
<head><meta charset="utf-8"></head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background:#f5f5f5; padding:24px;">
  <div style="max-width:480px; margin:0 auto; background:#fff; border-radius:16px; padding:32px; border:1px solid #e5e5e5;">
    <h2 style="margin:0 0 16px; color:#111;">%s</h2>
    <p style="margin:0 0 24px; color:#444; line-height:1.5;">
      Recebeu um convite para entrar no Cladflow como %s em %s.
      Use o código abaixo no app ou no web para definir a sua palavra-passe.
      O código expira em %s.
    </p>
    <div style="font-size:32px; font-weight:700; letter-spacing:8px; text-align:center; padding:16px; background:#f5f5f5; border-radius:12px; color:#111;">
      %s
    </div>
    <p style="margin:24px 0 0; color:#888; font-size:13px; line-height:1.5;">
      Se não reconhece este convite, ignore este email.
    </p>
  </div>
</body>
</html>`, greeting, in.TargetType, academyName, in.ExpiresIn, in.Code)
}
