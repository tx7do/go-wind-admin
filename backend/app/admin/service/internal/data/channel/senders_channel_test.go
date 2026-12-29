package channel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/notify"

	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
)

func TestSenders_ChannelAndWrapSendFailure(t *testing.T) {
	email := &EmailSender{}
	require.Equal(t, notificationV1.Channel_EMAIL, email.Channel())

	webhook := &WebhookSender{}
	require.Equal(t, notificationV1.Channel_WEBHOOK, webhook.Channel())

	smsSender := &SmsSender{}
	errCfg := smsSender.wrapSendFailure(7, notify.ErrNotConfigured)
	require.ErrorIs(t, errCfg, ErrChannelNotConfigured)

	base := errors.New("provider timeout")
	errPlain := smsSender.wrapSendFailure(9, base)
	require.ErrorIs(t, errPlain, base)
	require.NotErrorIs(t, errPlain, ErrChannelNotConfigured)
}
