package types

type MessageScenario string

const (
	MessageScenarioRepoSync             MessageScenario = "repo-sync"
	MessageScenarioInternalNotification MessageScenario = "internal-notification"
	MessageScenarioEmailVerifyCode      MessageScenario = "email-verify-code"
	MessageScenarioAssetManagement      MessageScenario = "asset-management"
	MessageScenarioUserVerify           MessageScenario = "user-verify"
	MessageScenarioOrgVerify            MessageScenario = "org-verify"
	MessageScenarioOrgMember            MessageScenario = "org-member"
	MessageScenarioDiscussion           MessageScenario = "discussion"
	MessageScenarioRecharge             MessageScenario = "recharge"
	MessageScenarioLowBalance           MessageScenario = "low-balance"
	MessageScenarioRechargeSuccess      MessageScenario = "recharge-success"

	// SaaS recharge success reminder email. The portal supplies the recipient address.
	// Registered by hand; notify-gen does not own this scenario.
	MessageScenarioRechargeSuccessRemind MessageScenario = "recharge-success-remind"
	MessageScenarioWeeklyRecharges       MessageScenario = "weekly-recharges"
	MessageScenarioLLMLogSync            MessageScenario = "llmlog-sync"
	MessageScenarioLLMLogCuratedDataflow MessageScenario = "llmlog-curated-dataflow"
	MessageScenarioDeployment            MessageScenario = "deployment"
	MessageScenarioNegativeBalance       MessageScenario = "negative-balance"
	MessageScenarioResourceApplication   MessageScenario = "resource-application"

	// inviter pending award notification
	// @Scenario inviter-pending-award
	// @Channels internal-message, email
	// @PayloadFields amount
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Receive an inviter pending award",
	//      "content": "You receive an pending inviter award ${{.amount}}, it will be awarded on the 5th of next month"
	//    },
	//  },
	// }
	// @BuildTags saas
	MessageScenarioInviterPendingAward MessageScenario = "inviter-pending-award"

	// inviter award notification
	// @Scenario inviter-award
	// @Channels internal-message, email
	// @PayloadFields amount
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Receive an inviter award",
	//      "content": "You receive an inviter award ${{.amount}}"
	//    },
	//  },
	// }
	// @BuildTags saas
	MessageScenarioInviterAward MessageScenario = "inviter-award"

	// invitee award notification
	// @Scenario invitee-award
	// @Channels internal-message, email
	// @PayloadFields amount
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Receive an invitee award",
	//      "content": "You receive an invitee award ${{.amount}}"
	//    },
	//  },
	// }
	// @BuildTags saas
	MessageScenarioInviteeAward MessageScenario = "invitee-award"

	// invitation award be cancelled notification
	// @Scenario invitation-award-cancelled
	// @Channels internal-message, email
	// @PayloadFields amount
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Invitation award cancelled",
	//      "content": "Invitation award cancelled ${{.amount}}, since not used within 90 days"
	//    },
	//  },
	// }
	// @BuildTags saas
	MessageScenarioInvitationAwardCancelled MessageScenario = "invitation-award-cancelled"

	// agent instance updated notification
	// @Scenario agent-instance-updated
	// @Channels internal-message, email
	// @PayloadFields instance_type, instance_name
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Agent Instance Updated",
	//      "content": "Your agent instance '{{.instance_name}}' [{{.instance_type}}] has been successfully updated."
	//    },
	//  },
	// }
	// @BuildTags ce
	MessageScenarioAgentInstanceUpdated MessageScenario = "agent-instance-updated"

	// agent instance deleted notification
	// @Scenario agent-instance-deleted
	// @Channels internal-message, email
	// @PayloadFields instance_type, instance_name
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Agent Instance Deleted",
	//      "content": "Your agent instance '{{.instance_name}}' [{{.instance_type}}] has been successfully deleted."
	//    },
	//  },
	// }
	// @BuildTags ce
	MessageScenarioAgentInstanceDeleted MessageScenario = "agent-instance-deleted"

	// invoice created notification
	// @Scenario invoice-created
	// @Channels email
	// @PayloadFields user_name, phone, amount
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Invoice requested",
	//      "content": "User: {{.user_name}}, phone: {{.phone}}, invoice amount: ${{.amount}}"
	//    },
	//  },
	// }
	// @BuildTags saas
	MessageScenarioInvoiceCreated MessageScenario = "invoice-created"

	// invoice issued notification (email the user that their invoice is ready)
	// @Scenario invoice-issued
	// @Channels email
	// @PayloadFields user_name, invoice_title, amount, invoice_url
	// @Template {
	//  "email": {
	//    "en-US": {
	//      "title": "Your invoice is ready",
	//      "content": "Your invoice for ${{.amount}} has been issued. Follow the link to download it."
	//    },
	//  },
	// }
	// @BuildTags saas
	MessageScenarioInvoiceIssued MessageScenario = "invoice-issued"

	// csglite subscription notification (notify the operations mailbox when a
	// user subscribes to CSGLite). Registered by hand with a user lookup, so
	// notify-gen does not own this scenario.
	MessageScenarioCSGLiteSubscribed MessageScenario = "csglite-subscribed"

	// csgbot critical error notification
	MessageScenarioCSGBotCriticalError MessageScenario = "csgbot-critical-error"

	// agentichub feedback notification
	MessageScenarioAgentichubFeedback MessageScenario = "agentichub-feedback"

	// model dataset recommend notification
	// @Scenario model-dataset-recommend
	// @Channels email
	// @PayloadFields model_ids, dataset_ids
	// @Description send model dataset recommend email to all users
	MessageScenarioModelDatasetRecommend MessageScenario = "model-dataset-recommend"

	// gitlab issue feedback notification
	// @Scenario gitlab-issue-feedback
	// @Channels email
	// @PayloadFields user_email, user_name, language, event_type, issue_id, issue_title, comment
	// @BuildTags saas
	MessageScenarioGitlabIssueFeedback MessageScenario = "gitlab-issue-feedback"
)
