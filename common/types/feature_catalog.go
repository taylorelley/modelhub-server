package types

// This file is the license feature catalog: every feature flag and limit a
// license can carry. It is compiled into the binary on purpose, so a
// self-hosted customer cannot add a feature or change a default through the
// database, configuration or the file system.
//
// Adding an entry: declare the definition, add it to its product table with
// a category (ModelHub), status and en-US text, and implement its
// enforcement point. Only enforced features belong here. Keys are permanent
// once a license carries them: signed licenses and deployed servers both
// depend on the exact key, so a key is never renamed.
//
// Key rules (checked by TestFeatureCatalogRules):
//   - ModelHub: "<namespace>.<category>.<name>", category declared in the table.
//     feature.audit_log predates this rule and keeps its key; its category
//     comes from the table.
//   - CSGLite: "<namespace>.lite.<name>"; CSGLite owns the "lite" segment.
//   - namespace is "feature" for boolean flags and "quota" for integer limits.

// ModelHub feature flags.
var (
	// FeatureSystemAuditLog gates audit log access.
	FeatureSystemAuditLog = FeatureDefinition{Key: "feature.audit_log", Type: FeatureTypeBoolean, DefaultValue: true}
	// FeatureAssetMirror gates mirror administration (asset/mirror).
	FeatureAssetMirror = FeatureDefinition{Key: "feature.asset.mirror", Type: FeatureTypeBoolean, DefaultValue: true}
	// FeatureComputeManagement gates cluster, node and instance administration (compute/cluster, compute/node, compute/instance).
	FeatureComputeManagement = FeatureDefinition{Key: "feature.compute.management", Type: FeatureTypeBoolean, DefaultValue: true}
)

// CSGLite feature flags and limits.
// CSGLite (github.com/opencsgs/csglite) verifies licenses signed by this
// issuer with Product "CSGLite". Its keys carry a "lite." product segment so
// they cannot collide with ModelHub's own flags in this flat namespace, and they
// must match internal/license/features.go in the csglite repository verbatim.
var (
	FeatureLiteProviderPools   = FeatureDefinition{Key: "feature.lite.provider_pools", Type: FeatureTypeBoolean, DefaultValue: true}
	FeatureLiteObservability   = FeatureDefinition{Key: "feature.lite.observability", Type: FeatureTypeBoolean, DefaultValue: true}
	FeatureLiteRemoteAPIKeys   = FeatureDefinition{Key: "feature.lite.remote_api_keys", Type: FeatureTypeBoolean, DefaultValue: true}
	FeatureLiteAIApps          = FeatureDefinition{Key: "feature.lite.ai_apps", Type: FeatureTypeBoolean, DefaultValue: true}
	FeatureLiteRealtimeVoice   = FeatureDefinition{Key: "feature.lite.realtime_voice", Type: FeatureTypeBoolean, DefaultValue: true}
	FeatureLiteImageGeneration = FeatureDefinition{Key: "feature.lite.image_generation", Type: FeatureTypeBoolean, DefaultValue: true}
	// QuotaLiteMaxProviderPools caps configured provider pools; 0 means unlimited.
	QuotaLiteMaxProviderPools = FeatureDefinition{Key: "quota.lite.max_provider_pools", Type: FeatureTypeInt, DefaultValue: 0}
	// QuotaLiteMaxDevices caps the number of devices a CSGLite license may
	// activate. The value is published so the license issuer UI can display it;
	// the server always enforces types.CSGLiteMaxDevices and ignores any Extra
	// override carried by a license.
	QuotaLiteMaxDevices = FeatureDefinition{Key: "quota.lite.max_devices", Type: FeatureTypeInt, DefaultValue: CSGLiteMaxDevices}
)

// featureProducts returns the catalog in listing order. It is evaluated once
// when the registry is built; the registry keeps copies of the definitions,
// so reassigning an exported definition cannot alter the catalog.
func featureProducts() []featureProduct {
	return []featureProduct{
		{
			Name: string(LicenseProductModelHub),
			Categories: []featureCategory{
				{ID: "system", Text: map[string]featureText{
					"en-US": {Name: "System"},
				}},
				{ID: "asset", Text: map[string]featureText{
					"en-US": {Name: "Assets"},
				}},
				{ID: "compute", Text: map[string]featureText{
					"en-US": {Name: "Compute"},
				}},
			},
			Features: []featureEntry{
				{
					Definition: FeatureSystemAuditLog,
					Category:   "system",
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Audit log", Description: "Allow access to audit log functionality."},
					},
				},
				{
					Definition: FeatureAssetMirror,
					Category:   "asset",
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Mirror management", Description: "Allow administration of repository mirrors, mirror sources and synchronization tasks."},
					},
				},
				{
					Definition: FeatureComputeManagement,
					Category:   "compute",
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Compute management", Description: "Allow administration of compute clusters, nodes and running instances."},
					},
				},
			},
		},
		{
			Name:      string(LicenseProductCSGLite),
			KeyPrefix: "lite",
			Features: []featureEntry{
				{
					Definition: FeatureLiteProviderPools,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Provider pools and semantic routing", Description: "Allow CSGLite to group third-party model providers into pools with semantic routing."},
					},
				},
				{
					Definition: FeatureLiteObservability,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Observability", Description: "Allow CSGLite request tracing, trace inspection and dataset export from observed requests."},
					},
				},
				{
					Definition: FeatureLiteRemoteAPIKeys,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Remote API key authentication", Description: "Allow CSGLite to enforce API keys for remote callers and report per-key usage."},
					},
				},
				{
					Definition: FeatureLiteAIApps,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "AI Apps", Description: "Allow CSGLite to install and manage enterprise agent applications."},
					},
				},
				{
					Definition: FeatureLiteRealtimeVoice,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Realtime voice", Description: "Allow the CSGLite realtime speech (ASR + TTS) API."},
					},
				},
				{
					Definition: FeatureLiteImageGeneration,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Image generation", Description: "Allow CSGLite image generation and editing."},
					},
				},
				{
					Definition: QuotaLiteMaxProviderPools,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Maximum provider pools", Description: "Maximum number of provider pools a CSGLite instance may configure; 0 means unlimited."},
					},
				},
				{
					Definition: QuotaLiteMaxDevices,
					Status:     FeatureStatusActive,
					Text: map[string]featureText{
						"en-US": {Name: "Maximum devices", Description: "Maximum number of devices a CSGLite license may activate."},
					},
				},
			},
		},
	}
}
