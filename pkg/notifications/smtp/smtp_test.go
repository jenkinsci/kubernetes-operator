package smtp

import (
	"bytes"
	"io"
	"mime/quotedprintable"
	"net/mail"
	"testing"

	"github.com/jenkinsci/kubernetes-operator/api/v1alpha2"
	"github.com/jenkinsci/kubernetes-operator/pkg/notifications/event"
	"github.com/jenkinsci/kubernetes-operator/pkg/notifications/reason"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

const nilConst = "nil"

func TestGenerateMessage(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		crName := "test-jenkins"
		phase := event.PhaseBase
		level := v1alpha2.NotificationLevelInfo
		res := reason.NewUndefined(reason.KubernetesSource, []string{"test"}, []string{"test-verbose"}...)

		from := "from@jenkins.local"
		to := "to@jenkins.local"

		e := event.Event{
			Jenkins: v1alpha2.Jenkins{
				ObjectMeta: metav1.ObjectMeta{
					Name: crName,
				},
			},
			Phase:  phase,
			Level:  level,
			Reason: res,
		}
		s := SMTP{
			k8sClient: fake.NewClientBuilder().Build(),
			config: v1alpha2.Notification{
				LoggingLevel: level,
				SMTP: &v1alpha2.SMTP{
					From: from,
					To:   to,
				},
			},
		}
		message := s.generateMessage(e)
		assert.NotNil(t, message)
	})

	t.Run("with nils", func(t *testing.T) {
		crName := nilConst
		phase := event.PhaseBase
		level := v1alpha2.NotificationLevelInfo
		res := reason.NewUndefined(reason.KubernetesSource, []string{nilConst}, []string{nilConst}...)

		from := nilConst
		to := nilConst

		e := event.Event{
			Jenkins: v1alpha2.Jenkins{
				ObjectMeta: metav1.ObjectMeta{
					Name: crName,
				},
			},
			Phase:  phase,
			Level:  level,
			Reason: res,
		}
		s := SMTP{
			k8sClient: fake.NewClientBuilder().Build(),
			config: v1alpha2.Notification{
				LoggingLevel: level,
				SMTP: &v1alpha2.SMTP{
					From: from,
					To:   to,
				},
			},
		}
		message := s.generateMessage(e)
		assert.NotNil(t, message)
	})

	t.Run("with empty strings", func(t *testing.T) {
		crName := ""
		phase := event.PhaseBase
		level := v1alpha2.NotificationLevelInfo
		res := reason.NewUndefined(reason.KubernetesSource, []string{""}, []string{""}...)

		from := ""
		to := ""

		e := event.Event{
			Jenkins: v1alpha2.Jenkins{
				ObjectMeta: metav1.ObjectMeta{
					Name: crName,
				},
			},
			Phase:  phase,
			Level:  level,
			Reason: res,
		}
		s := SMTP{
			k8sClient: fake.NewClientBuilder().Build(),
			config: v1alpha2.Notification{
				LoggingLevel: level,
				SMTP: &v1alpha2.SMTP{
					From: from,
					To:   to,
				},
			},
		}
		message := s.generateMessage(e)
		assert.NotNil(t, message)
	})
}

func TestGenerateMessageReasons(t *testing.T) {
	for _, tt := range []struct {
		name    string
		verbose bool
		reasons []string
		want    string
	}{
		{
			name:    "keeps the end of the last reason",
			reasons: []string{"EOF on channel nil"},
			want:    "<ul><li>EOF on channel nil</li></ul>",
		},
		{
			name:    "escapes HTML",
			reasons: []string{"at Script1.<init>(Script1.groovy:3)"},
			want:    "<ul><li>at Script1.&lt;init&gt;(Script1.groovy:3)</li></ul>",
		},
		{
			name:    "several verbose reasons",
			verbose: true,
			reasons: []string{"first", "/var/lib/kubelet/cgi"},
			want:    "<ul><li>first</li><li>/var/lib/kubelet/cgi</li></ul>",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := reason.NewUndefined(reason.KubernetesSource, tt.reasons)
			s := SMTP{config: v1alpha2.Notification{Verbose: tt.verbose, SMTP: &v1alpha2.SMTP{}}}

			var raw bytes.Buffer
			_, err := s.generateMessage(event.Event{Reason: res}).WriteTo(&raw)
			assert.NoError(t, err)
			message, err := mail.ReadMessage(&raw)
			assert.NoError(t, err)
			body, err := io.ReadAll(quotedprintable.NewReader(message.Body))
			assert.NoError(t, err)

			assert.Contains(t, string(body), "<h3>"+tt.want+"</h3>")
		})
	}
}
