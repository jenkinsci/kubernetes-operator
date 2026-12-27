package plugins

const (
	configurationAsCodePlugin           = "configuration-as-code:2165.vcf993974c8eb_"
	gitPlugin                           = "git:5.11.1"
	jobDslPlugin                        = "job-dsl:3775.vcb_e6f48888f3"
	kubernetesPlugin                    = "kubernetes:4568.v451eb_61b_83ea_"
	kubernetesCredentialsProviderPlugin = "kubernetes-credentials-provider:1.324.v5271cd145cb_1"
	// Depends on workflow-job which should be automatically downloaded
	// Hardcoding the workflow-job version leads to frequent breakage
	workflowAggregatorPlugin = "workflow-aggregator:608.v67378e9d3db_1"
)

// basePluginsList contains plugins to install by operator.
var basePluginsList = []Plugin{
	Must(New(configurationAsCodePlugin)),
	Must(New(gitPlugin)),
	Must(New(jobDslPlugin)),
	Must(New(kubernetesPlugin)),
	Must(New(kubernetesCredentialsProviderPlugin)),
	Must(New(workflowAggregatorPlugin)),
}

// BasePlugins returns list of plugins to install by operator.
func BasePlugins() []Plugin {
	return basePluginsList
}
