package graph

import (
	"crawlagi/pkg/config"
	"crawlagi/pkg/controller"
	"crawlagi/pkg/database"
	"crawlagi/pkg/database/knowledge"
	"crawlagi/pkg/graph/subscriptions"
	"crawlagi/pkg/providers"
	"crawlagi/pkg/server/auth"
	"crawlagi/pkg/server/update"
	"crawlagi/pkg/templates"
	"crawlagi/pkg/timezone"

	"github.com/sirupsen/logrus"
	"github.com/vxcontrol/cloud/anonymizer"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	DB              database.Querier
	Config          *config.Config
	Logger          *logrus.Entry
	TokenCache      *auth.TokenCache
	DefaultPrompter templates.Prompter
	ProvidersCtrl   providers.ProviderController
	Controller      controller.FlowController
	Subscriptions   subscriptions.SubscriptionsController
	Knowledge       knowledge.KnowledgeStore
	Replacer        anonymizer.Replacer
	Updates         *update.Service
	Timezones       *timezone.Catalog
}
