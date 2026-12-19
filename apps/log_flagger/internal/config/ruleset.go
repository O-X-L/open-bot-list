package config

// List of check-result flag-pairs
// If all check-flags exist - the resulting flags get applied
// Only one rule can be matched! Fallback/Catchall rules should be placed below specific ones!
// see also: https://github.com/O-X-L/open-bot-list/tree/latest/flagging
var FLAGGING_RULESET = [][][]string{
	{ // Scanners from Tor-Network
		[]string{"org_proxy_tor", "fingerprint_scanner_tls_ja4"}, // <== flags to check/match
		[]string{"bot_scanner"},                                  // <== resulting flags if all matched
	},
	{ // Script-Bots from Tor-Network
		[]string{"org_proxy_tor", "fingerprint_script_tls_ja4"},
		[]string{"bot_script"},
	},
	{
		[]string{"org_proxy_tor", "http_user_agent_crawler"},
		[]string{"bot_crawler", "crawler_spoofed"},
	},
	{
		[]string{"org_proxy_tor", "http_user_agent_ai"},
		[]string{"bot_crawler", "crawler_spoofed"},
	},
	// ### AI ###
	{
		[]string{"src_net_crawler_apple", "http_user_agent_crawler_applebot_extended"},
		[]string{"bot_crawler", "crawler_ai_data", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_openai_search", "http_user_agent_crawler_openai_search"},
		[]string{"bot_crawler", "crawler_search", "crawler_ai_user", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_openai_user", "http_user_agent_crawler_openai_user"},
		[]string{"bot_crawler", "crawler_user", "crawler_ai_user", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_openai_aidata", "src_net_crawler_openai_aidata"},
		[]string{"bot_crawler", "crawler_ai_data", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_perplexity_user", "http_user_agent_crawler_perplexity_user"},
		[]string{"bot_crawler", "crawler_user", "crawler_ai_user", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_perplexity_aidata", "http_user_agent_crawler_perplexity_aidata"},
		[]string{"bot_crawler", "crawler_ai_data", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_mistralai", "http_user_agent_crawler_mistral_user"},
		[]string{"bot_crawler", "crawler_user", "crawler_ai_user", "crawler_ai_data", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_duckduckgo_aiuser", "http_user_agent_crawler_duckduckgo_aiuser"},
		[]string{"bot_crawler", "crawler_user", "crawler_ai_user", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_amazon_main", "http_user_agent_crawler_amazon_main"},
		[]string{"bot_crawler", "crawler_ai_data", "org_amazon"},
	},
	{ // todo: meta/facebook IP-verification
		[]string{"http_user_agent_crawler_meta_aidata"},
		[]string{"bot_crawler", "crawler_ai_data", "org_meta"},
	},
	{ // todo: alibaba IP-verification
		[]string{"http_user_agent_crawler_alibaba_aidata"},
		[]string{"bot_crawler", "crawler_ai_data", "org_alibaba"},
	},
	{ // todo: exaAI IP-verification
		[]string{"http_user_agent_crawler_exa_aisearch"},
		[]string{"bot_crawler", "crawler_ai_user", "org_exa"},
	},
	{ // todo: cohereAI IP-verification
		[]string{"http_user_agent_crawler_cohere_ai"},
		[]string{"bot_crawler", "crawler_user", "crawler_ai_user", "crawler_ai_data", "org_cohere"},
	},
	{ // Google-Extended
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_aidata1"},
		[]string{"bot_crawler", "crawler_ai_data", "crawler_verified"},
	},
	{ // Google-LLM-Research
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_aidata2"},
		[]string{"bot_crawler", "crawler_ai_data", "crawler_verified"},
	},
	{ // Google Gemini Deep-Research
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_aidata3"},
		[]string{"bot_crawler", "crawler_ai_data", "crawler_verified"},
	},
	{ // Google-CloudVertexBot
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_aiuser1"},
		[]string{"bot_crawler", "crawler_user", "crawler_ai_user", "crawler_verified"},
	},
	{ // GoogleAI-ContentFetcher
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_aiuser2"},
		[]string{"bot_crawler", "crawler_user", "crawler_ai_user", "crawler_verified"},
	},
	// ### AI - UA-only (no IP-verification available) ###
	{ // todo: anthropic IP-verification
		[]string{"http_user_agent_crawler_anthropic_claudebot"},
		[]string{"bot_crawler", "crawler_ai_data", "org_anthropic"},
	},
	{
		[]string{"http_user_agent_crawler_anthropic_claudeuser"},
		[]string{"bot_crawler", "crawler_ai_user", "org_anthropic"},
	},
	{
		[]string{"http_user_agent_crawler_anthropic_claudesearch"},
		[]string{"bot_crawler", "crawler_ai_user", "org_anthropic"},
	},
	{
		[]string{"http_user_agent_crawler_anthropic_claudeagent"},
		[]string{"bot_crawler", "crawler_ai_user", "org_anthropic"},
	},
	{
		[]string{"http_user_agent_crawler_anthropic_claudecode"},
		[]string{"bot_crawler", "crawler_ai_user", "org_anthropic"},
	},
	{
		[]string{"http_user_agent_crawler_anthropic_anthropicai"},
		[]string{"bot_crawler", "crawler_ai_data", "org_anthropic"},
	},
	{
		[]string{"http_user_agent_crawler_grok"},
		[]string{"bot_crawler", "crawler_ai_data", "org_xai"},
	},
	{
		[]string{"http_user_agent_crawler_deepseek"},
		[]string{"bot_crawler", "crawler_ai_data", "org_deepseek"},
	},
	{
		[]string{"http_user_agent_crawler_bytedance_bytespider"},
		[]string{"bot_crawler", "crawler_ai_data", "org_bytedance"},
	},
	{
		[]string{"http_user_agent_crawler_bytedance_doubao"},
		[]string{"bot_crawler", "crawler_ai_user", "org_bytedance"},
	},
	{
		[]string{"http_user_agent_crawler_tiktok_spider"},
		[]string{"bot_crawler", "crawler_ai_data", "org_tiktok"},
	},
	{
		[]string{"http_user_agent_crawler_baidu_ernie"},
		[]string{"bot_crawler", "crawler_ai_data", "org_baidu"},
	},
	{
		[]string{"http_user_agent_crawler_baidu_yiyan"},
		[]string{"bot_crawler", "crawler_ai_data", "org_baidu"},
	},
	{
		[]string{"http_user_agent_crawler_alibaba_qwen"},
		[]string{"bot_crawler", "crawler_ai_data", "org_alibaba"},
	},
	{
		[]string{"http_user_agent_crawler_alibaba_tongyi"},
		[]string{"bot_crawler", "crawler_ai_data", "org_alibaba"},
	},
	{
		[]string{"http_user_agent_crawler_huawei_pangu"},
		[]string{"bot_crawler", "crawler_ai_data", "org_huawei"},
	},
	{
		[]string{"http_user_agent_crawler_moonshot_kimi"},
		[]string{"bot_crawler", "crawler_ai_user", "org_moonshot"},
	},
	{
		[]string{"http_user_agent_crawler_moonshot"},
		[]string{"bot_crawler", "crawler_ai_data", "org_moonshot"},
	},
	{
		[]string{"http_user_agent_crawler_openai_ads"},
		[]string{"bot_crawler", "crawler_ai_data", "org_openai"},
	},
	{
		[]string{"http_user_agent_crawler_meta_externalfetcher"},
		[]string{"bot_crawler", "crawler_ai_data", "org_meta"},
	},
	{
		[]string{"http_user_agent_crawler_meta_webindexer"},
		[]string{"bot_crawler", "crawler_ai_data", "org_meta"},
	},
	{
		[]string{"http_user_agent_crawler_meta_facebookbot"},
		[]string{"bot_crawler", "crawler_ai_data", "org_meta"},
	},
	{
		[]string{"http_user_agent_crawler_microsoft_azureai"},
		[]string{"bot_crawler", "crawler_ai_data", "org_microsoft"},
	},
	{
		[]string{"http_user_agent_crawler_amazon_search"},
		[]string{"bot_crawler", "crawler_ai_data", "org_amazon"},
	},
	{
		[]string{"http_user_agent_crawler_amazon_buyforme"},
		[]string{"bot_crawler", "crawler_ai_user", "org_amazon"},
	},
	{
		[]string{"http_user_agent_crawler_amazon_kendra"},
		[]string{"bot_crawler", "crawler_ai_data", "org_amazon"},
	},
	{
		[]string{"http_user_agent_crawler_mistral_index"},
		[]string{"bot_crawler", "crawler_ai_data", "org_mistral"},
	},
	{
		[]string{"http_user_agent_crawler_mistral_training"},
		[]string{"bot_crawler", "crawler_ai_data", "org_mistral"},
	},
	{
		[]string{"http_user_agent_crawler_cohere_training"},
		[]string{"bot_crawler", "crawler_ai_data", "org_cohere"},
	},
	{
		[]string{"http_user_agent_crawler_google_other"},
		[]string{"bot_crawler", "crawler_ai_data", "org_google"},
	},
	{
		[]string{"http_user_agent_crawler_google_agent"},
		[]string{"bot_crawler", "crawler_ai_user", "org_google"},
	},
	{
		[]string{"http_user_agent_crawler_google_gemininotebook"},
		[]string{"bot_crawler", "crawler_ai_user", "org_google"},
	},
	{
		[]string{"http_user_agent_crawler_google_notebooklm"},
		[]string{"bot_crawler", "crawler_ai_user", "org_google"},
	},
	{
		[]string{"http_user_agent_crawler_you"},
		[]string{"bot_crawler", "crawler_ai_data", "org_you"},
	},
	{
		[]string{"http_user_agent_crawler_firecrawl"},
		[]string{"bot_crawler", "crawler_ai_user", "org_firecrawl"},
	},
	{
		[]string{"http_user_agent_crawler_tavily"},
		[]string{"bot_crawler", "crawler_ai_data", "org_tavily"},
	},
	{
		[]string{"http_user_agent_crawler_phind"},
		[]string{"bot_crawler", "crawler_ai_data", "org_phind"},
	},
	{
		[]string{"http_user_agent_crawler_iask"},
		[]string{"bot_crawler", "crawler_ai_data", "org_iask"},
	},
	{
		[]string{"http_user_agent_crawler_ai2"},
		[]string{"bot_crawler", "crawler_ai_data", "org_ai2"},
	},
	{
		[]string{"http_user_agent_crawler_laion"},
		[]string{"bot_crawler", "crawler_ai_data", "org_laion"},
	},
	{
		[]string{"http_user_agent_crawler_cloudflare_autorag"},
		[]string{"bot_crawler", "crawler_ai_data", "org_cloudflare"},
	},
	{
		[]string{"http_user_agent_crawler_chatglm"},
		[]string{"bot_crawler", "crawler_ai_data", "org_zhipu"},
	},
	{
		[]string{"http_user_agent_crawler_tencent_hunyuan"},
		[]string{"bot_crawler", "crawler_ai_data", "org_tencent"},
	},
	{
		[]string{"http_user_agent_crawler_kagi"},
		[]string{"bot_crawler", "crawler_ai_data", "org_kagi"},
	},
	// ### CRAWLERS ###
	{
		[]string{"src_net_crawler_apple", "http_user_agent_crawler_applebot"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_duckduckgo_search", "http_user_agent_crawler_duckduckgo_search"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_amazon_user", "http_user_agent_crawler_amazon_user"},
		[]string{"bot_crawler", "crawler_user", "org_amazon"},
	},
	{ // todo: meta/facebook IP-verification
		[]string{"http_user_agent_crawler_meta_ads"},
		[]string{"bot_crawler", "crawler_socialmedia", "crawler_ads", "org_meta"},
	},
	{ // todo: meta/facebook IP-verification
		[]string{"http_user_agent_crawler_meta_user"},
		[]string{"bot_crawler", "crawler_socialmedia", "crawler_user", "org_meta"},
	},
	{ // todo: meta/facebook IP-verification
		[]string{"http_user_agent_crawler_meta_facebook"},
		[]string{"bot_crawler", "crawler_socialmedia", "org_meta"},
	},
	{
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_search"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_image"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_video"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{ // todo: user-agent matching
		[]string{"src_net_crawler_google_user1"},
		[]string{"bot_crawler", "crawler_user", "crawler_verified"},
	},
	{ // todo: user-agent matching
		[]string{"src_net_crawler_google_user2"},
		[]string{"bot_crawler", "crawler_user", "crawler_verified"},
	},
	{ // todo: user-agent matching
		[]string{"src_net_crawler_google_user3"},
		[]string{"bot_crawler", "crawler_user", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_google_special", "http_user_agent_crawler_google_ads1"},
		[]string{"bot_crawler", "crawler_ads", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_google_special", "http_user_agent_crawler_google_ads2"},
		[]string{"bot_crawler", "crawler_ads", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_store"},
		[]string{"bot_crawler", "crawler_ecommerce", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_google_special", "http_user_agent_crawler_google_fallback"},
		[]string{"bot_crawler", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_google_common", "http_user_agent_crawler_google_fallback"},
		[]string{"bot_crawler", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_microsoft_bing", "http_user_agent_crawler_microsoft_bing"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_microsoft_bing", "http_user_agent_crawler_microsoft_msn"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_ecom_stripe", "http_user_agent_ecom_stripe"},
		[]string{"bot_crawler", "crawler_ecommerce", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_ecom_idealo", "http_user_agent_ecom_idealo_csv"},
		[]string{"bot_crawler", "crawler_ecommerce", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_ecom_idealo", "http_user_agent_ecom_idealo_fallback"},
		[]string{"bot_crawler", "crawler_ecommerce", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_ahrefs", "http_user_agent_crawler_ahrefs"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_commoncrawl", "http_user_agent_crawler_commoncrawl"},
		[]string{"bot_crawler", "crawler_ai_data", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_qwant", "http_user_agent_crawler_qwant"},
		[]string{"bot_crawler", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_seekport", "http_user_agent_crawler_seekport"},
		[]string{"bot_crawler", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_mojeek", "http_user_agent_crawler_mojeek"},
		[]string{"bot_crawler", "crawler_search", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_observer", "http_user_agent_crawler_observer"},
		[]string{"bot_crawler", "crawler_verified"},
	},
	{ // todo: baidu IP-verification
		[]string{"http_user_agent_crawler_baidu"},
		[]string{"bot_crawler", "crawler_search", "org_baidu"},
	},
	{
		[]string{"http_user_agent_crawler_twitter"},
		[]string{"bot_crawler", "crawler_socialmedia", "org_twitter"},
	},
	{
		[]string{"http_user_agent_crawler_naver"},
		[]string{"bot_crawler", "crawler_search", "org_naver"},
	},
	{
		[]string{"http_user_agent_crawler_naver_yeti"},
		[]string{"bot_crawler", "crawler_search", "org_naver"},
	},
	{
		[]string{"http_user_agent_crawler_360"},
		[]string{"bot_crawler", "crawler_search", "org_360"},
	},
	{
		[]string{"http_user_agent_crawler_telegram"},
		[]string{"bot_crawler", "crawler_socialmedia", "org_telegram"},
	},
	{
		[]string{"http_user_agent_crawler_mailru"},
		[]string{"bot_crawler", "crawler_search", "org_mailru"},
	},
	// ### MONITORING ###
	{
		[]string{"src_net_crawler_mon_uptimerobot", "http_user_agent_mon_uptimerobot"},
		[]string{"bot_crawler", "crawler_monitoring", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_mon_betterstack", "http_user_agent_mon_betteruptime"},
		[]string{"bot_crawler", "crawler_monitoring", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_mon_solarwinds", "http_user_agent_mon_solarwinds"},
		[]string{"bot_crawler", "crawler_monitoring", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_mon_catchpoint", "http_user_agent_mon_catchpoint"},
		[]string{"bot_crawler", "crawler_monitoring", "crawler_verified"},
	},
	{
		[]string{"src_net_crawler_mon_qualys"},
		[]string{"bot_crawler", "crawler_monitoring"},
	},
	{
		[]string{"src_net_crawler_mon_statuscake", "http_user_agent_mon_statuscake"},
		[]string{"bot_crawler", "crawler_monitoring", "crawler_verified"},
	},
	// ### IMPLICIT ###
	{
		[]string{"http_user_agent_scanner"},
		[]string{"bot_scanner"},
	},
	{
		[]string{"http_user_agent_script"},
		[]string{"bot_script"},
	},
	{
		[]string{"http_user_agent_ai"},
		[]string{"bot_crawler", "crawler_ai_data"},
	},
	{
		[]string{"http_user_agent_software"},
		[]string{"bot_software"},
	},
	{
		[]string{"http_user_agent_crawler"},
		[]string{"bot_crawler"},
	},
	{
		[]string{"http_user_agent_ecommerce"},
		[]string{"bot_crawler", "crawler_ecommerce"},
	},
	{
		[]string{"http_user_agent_monitoring"},
		[]string{"bot_crawler", "crawler_monitoring"},
	},
	{
		[]string{"http_user_agent_ai"},
		[]string{"bot_crawler"},
	},
	{
		[]string{"fingerprint_scanner_tls_ja4"},
		[]string{"bot_scanner"},
	},
	{
		[]string{"fingerprint_script_tls_ja4"},
		[]string{"bot_script"},
	},
}

var FALLBACK_SPOOFED_UA_SUB = []string{
	"google",
	"bing",
	"gptbot",
}
