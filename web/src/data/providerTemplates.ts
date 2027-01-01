// Provider and free-model templates used to prefill the "Real accounts" and
// "Real models" creation forms. Templates only contain public, non-secret
// endpoint metadata; users still need to register and paste their own API key.
// Free-model lists change frequently — each template carries a verified date
// and the UI tells users to confirm against the provider's own model list.
import { locale, type Locale } from '@/i18n'

export type LocalizedText = Partial<Record<Locale, string>> & { en: string; zh: string }

export interface FreeModelTemplate {
  model_id: string
  context_window: number
  max_output_tokens: number
  description: LocalizedText
}

export interface ProviderTemplate {
  id: string
  name: string
  openai_enabled: boolean
  openai_base_url: string
  anthropic_enabled: boolean
  anthropic_base_url: string
  description: LocalizedText
  /** Where the user applies for an API key. */
  key_url: string
  /** Official model list / pricing page, when known. */
  models_url?: string
  free_models: FreeModelTemplate[]
  /** Last time the free-model list was checked against public sources. */
  verified_at: string
}

export const TEMPLATES_VERIFIED_AT = '2026-12'

export const providerTemplates: ProviderTemplate[] = [
  {
    id: 'openai',
    name: 'OpenAI',
    openai_enabled: true,
    openai_base_url: 'https://api.openai.com/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'OpenAI 官方 API，按量付费。BaseURL 固定为 https://api.openai.com/v1。',
      en: 'Official OpenAI API, pay as you go. BaseURL is https://api.openai.com/v1.',
    },
    key_url: 'https://platform.openai.com/api-keys',
    models_url: 'https://platform.openai.com/docs/models',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'anthropic',
    name: 'Anthropic',
    openai_enabled: false,
    openai_base_url: '',
    anthropic_enabled: true,
    anthropic_base_url: 'https://api.anthropic.com',
    description: {
      zh: 'Anthropic 官方 Messages API，按量付费。仅启用 Anthropic 格式。',
      en: 'Official Anthropic Messages API, pay as you go. Anthropic format only.',
    },
    key_url: 'https://console.anthropic.com/settings/keys',
    models_url: 'https://docs.anthropic.com/en/docs/about-claude/models',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'deepseek',
    name: 'DeepSeek',
    openai_enabled: true,
    openai_base_url: 'https://api.deepseek.com',
    anthropic_enabled: true,
    anthropic_base_url: 'https://api.deepseek.com/anthropic',
    description: {
      zh: 'DeepSeek 开放平台，同时支持 OpenAI 与 Anthropic 兼容接口。无长期免费模型，单价较低。',
      en: 'DeepSeek platform with both OpenAI- and Anthropic-compatible endpoints. No permanent free tier; low per-token pricing.',
    },
    key_url: 'https://platform.deepseek.com/api_keys',
    models_url: 'https://api-docs.deepseek.com/quick_start/pricing',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'zhipu',
    name: '智谱 GLM',
    openai_enabled: true,
    openai_base_url: 'https://open.bigmodel.cn/api/paas/v4',
    anthropic_enabled: true,
    anthropic_base_url: 'https://open.bigmodel.cn/api/anthropic',
    description: {
      zh: '智谱开放平台（BigModel），提供多款长期免费的 Flash 系列模型，需注册并实名认证。注意 GLM-5.3-Flash 等部分型号为收费模型。',
      en: 'Zhipu BigModel platform. Several Flash models are free long-term; sign-up and real-name verification required. Some Flash variants (e.g. GLM-5.3-Flash) are paid.',
    },
    key_url: 'https://open.bigmodel.cn/usercenter/apikeys',
    models_url: 'https://docs.bigmodel.cn/cn/guide/start/pricing',
    free_models: [
      {
        model_id: 'glm-4.7-flash',
        context_window: 200000,
        max_output_tokens: 128000,
        description: {
          zh: '免费 · 200K 上下文 · 支持工具调用与思考模式，每日限额以控制台为准。',
          en: 'Free · 200K context · tool calling and thinking mode; check the console for daily limits.',
        },
      },
      {
        model_id: 'glm-4-flash-250414',
        context_window: 128000,
        max_output_tokens: 16384,
        description: {
          zh: '免费 · 轻量文本模型，适合摘要、翻译等简单任务。',
          en: 'Free · lightweight text model for summarization and translation.',
        },
      },
      {
        model_id: 'glm-z1-flash',
        context_window: 128000,
        max_output_tokens: 16384,
        description: {
          zh: '免费 · 推理型 Flash 模型。',
          en: 'Free · reasoning-oriented Flash model.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'siliconflow',
    name: '硅基流动 SiliconFlow',
    openai_enabled: true,
    openai_base_url: 'https://api.siliconflow.cn/v1',
    anthropic_enabled: true,
    anthropic_base_url: 'https://api.siliconflow.cn',
    description: {
      zh: '硅基流动（国内站 api.siliconflow.cn，国际站 api.siliconflow.com），支持 OpenAI 与 Anthropic 兼容接口。价格页标“免费”的模型可 0 元调用，需实名认证；模型 ID 通常带“组织/模型”前缀。',
      en: 'SiliconFlow (api.siliconflow.cn in China, api.siliconflow.com internationally) offers OpenAI- and Anthropic-compatible endpoints. Models marked free on the pricing page cost 0; real-name verification required. Model IDs usually carry an "org/model" prefix.',
    },
    key_url: 'https://cloud.siliconflow.cn/account/ak',
    models_url: 'https://cloud.siliconflow.cn/models',
    free_models: [
      {
        model_id: 'THUDM/GLM-Z1-9B-0414',
        context_window: 128000,
        max_output_tokens: 32768,
        description: {
          zh: '免费 · 需实名认证，免费名单以模型广场标注为准。',
          en: 'Free · real-name verification required; confirm the free label in the model catalog.',
        },
      },
      {
        model_id: 'Tencent/Hunyuan-MT-7B',
        context_window: 32000,
        max_output_tokens: 4096,
        description: {
          zh: '免费 · 翻译专用小模型，需实名认证。',
          en: 'Free · small translation model; real-name verification required.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'bailian',
    name: '阿里云百炼',
    openai_enabled: true,
    openai_base_url: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: '阿里云百炼 DashScope 的 OpenAI 兼容模式（国际站地址为 dashscope-intl.aliyuncs.com）。新用户通常有各模型赠送额度；Anthropic 兼容地址以百炼控制台为准，可另建真实账户配置。',
      en: 'Alibaba Cloud Bailian DashScope OpenAI-compatible mode (international: dashscope-intl.aliyuncs.com). New users get trial tokens. Use a separate account for its Anthropic endpoint if offered in your console.',
    },
    key_url: 'https://bailian.console.aliyun.com/',
    models_url: 'https://help.aliyun.com/zh/model-studio/models',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'moonshot',
    name: 'Kimi / Moonshot',
    openai_enabled: true,
    openai_base_url: 'https://api.moonshot.cn/v1',
    anthropic_enabled: true,
    anthropic_base_url: 'https://api.moonshot.cn/anthropic',
    description: {
      zh: '月之暗面 Kimi 开放平台，支持 OpenAI 与 Anthropic 兼容接口。按量付费，国际站为 api.moonshot.ai。',
      en: 'Moonshot AI (Kimi) platform with OpenAI- and Anthropic-compatible endpoints. Pay as you go; international host is api.moonshot.ai.',
    },
    key_url: 'https://platform.moonshot.cn/console/api-keys',
    models_url: 'https://platform.moonshot.cn/docs/pricing/chat',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'minimax',
    name: 'MiniMax',
    openai_enabled: true,
    openai_base_url: 'https://api.minimax.io/v1',
    anthropic_enabled: true,
    anthropic_base_url: 'https://api.minimax.io/anthropic',
    description: {
      zh: 'MiniMax 开放平台，支持 OpenAI 与 Anthropic 兼容接口。国内平台可使用 api.minimaxi.com 对应地址。按量付费。',
      en: 'MiniMax platform with OpenAI- and Anthropic-compatible endpoints. Mainland China accounts may use the equivalent api.minimaxi.com hosts. Pay as you go.',
    },
    key_url: 'https://platform.minimax.io/',
    models_url: 'https://platform.minimax.io/docs/guides/models-intro',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'openrouter',
    name: 'OpenRouter',
    openai_enabled: true,
    openai_base_url: 'https://openrouter.ai/api/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'OpenRouter 聚合网关，带有 :free 后缀的模型可免费调用。免费层限制约 20 次/分钟、50 次/天；历史充值满 $10 后提升到 1000 次/天。免费模型池经常变化，请以官网列表为准。',
      en: 'OpenRouter aggregator; models with the :free suffix are free to call. Free tier is about 20 req/min and 50 req/day, raised to 1,000/day after a one-time $10 credit purchase. The free pool changes often; check the official list.',
    },
    key_url: 'https://openrouter.ai/keys',
    models_url: 'https://openrouter.ai/models?max_price=0',
    free_models: [
      {
        model_id: 'openrouter/free',
        context_window: 200000,
        max_output_tokens: 32768,
        description: {
          zh: '免费 · 随机路由到当前可用的免费模型，不确定具体模型时作为兜底。',
          en: 'Free · routes to a currently available free model; good fallback when unsure which to pick.',
        },
      },
      {
        model_id: 'z-ai/glm-5.3:free',
        context_window: 200000,
        max_output_tokens: 65536,
        description: {
          zh: '免费 · GLM-5.3 免费变体，支持工具调用（以官网标注为准）。',
          en: 'Free · GLM-5.3 free variant; tool calling per the official listing.',
        },
      },
      {
        model_id: 'google/gemma-4-26b-a4b-it:free',
        context_window: 128000,
        max_output_tokens: 16384,
        description: {
          zh: '免费 · Google Gemma 4 开源模型免费变体。',
          en: 'Free · free variant of Google Gemma 4 open model.',
        },
      },
      {
        model_id: 'nvidia/nemotron-3.5-lightning:free',
        context_window: 131072,
        max_output_tokens: 16384,
        description: {
          zh: '免费 · NVIDIA Nemotron 免费变体。',
          en: 'Free · NVIDIA Nemotron free variant.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'gemini',
    name: 'Google Gemini',
    openai_enabled: true,
    openai_base_url: 'https://generativelanguage.googleapis.com/v1beta/openai',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'Google AI Studio 的 OpenAI 兼容端点（原生 Gemini API 使用 query 参数鉴权，无法直接接入）。Gemini API 按项目提供免费层，限额随模型不同；免费层数据可能用于改进 Google 产品，勿发送敏感内容。',
      en: 'Google AI Studio OpenAI-compatible endpoint (the native Gemini API authenticates via query params and cannot be used here). Gemini API offers a per-project free tier with model-specific limits. Free-tier data may be used to improve Google products; avoid sensitive content.',
    },
    key_url: 'https://aistudio.google.com/apikey',
    models_url: 'https://aistudio.google.com/',
    free_models: [
      {
        model_id: 'gemini-3.5-flash-lite',
        context_window: 1000000,
        max_output_tokens: 65536,
        description: {
          zh: '免费层 · 约 15 RPM / 500 次/天（按项目计），模型 ID 以 AI Studio 为准。',
          en: 'Free tier · roughly 15 RPM / 500 requests per day per project; confirm the model ID in AI Studio.',
        },
      },
      {
        model_id: 'gemini-3.1-flash-lite',
        context_window: 1000000,
        max_output_tokens: 65536,
        description: {
          zh: '免费层 · 约 15 RPM / 500 次/天（按项目计）。',
          en: 'Free tier · roughly 15 RPM / 500 requests per day per project.',
        },
      },
      {
        model_id: 'gemini-3.8-flash',
        context_window: 1000000,
        max_output_tokens: 65536,
        description: {
          zh: '免费层 · 限额很低（约 5 RPM / 20 次/天），模型 ID 以 AI Studio 为准。',
          en: 'Free tier · very low quota (about 5 RPM / 20 requests per day); confirm the model ID in AI Studio.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'groq',
    name: 'Groq',
    openai_enabled: true,
    openai_base_url: 'https://api.groq.com/openai/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'Groq Cloud 的 OpenAI 兼容接口。免费层自 2026-12-14 起收紧为约 10 RPM / 100 次/天，部分模型为评估（Preview）状态可能随时下线。',
      en: 'Groq Cloud OpenAI-compatible API. Since 2026-12-14 the free tier is about 10 RPM / 100 requests per day; some models are preview-only and may be retired at short notice.',
    },
    key_url: 'https://console.groq.com/keys',
    models_url: 'https://console.groq.com/docs/models',
    free_models: [
      {
        model_id: 'openai/gpt-oss-120b',
        context_window: 131072,
        max_output_tokens: 32768,
        description: {
          zh: '免费层 · 开源权重推理模型，支持工具调用；10 RPM / 100 次/天。',
          en: 'Free tier · open-weight reasoning model with tool calling; 10 RPM / 100 requests per day.',
        },
      },
      {
        model_id: 'openai/gpt-oss-20b',
        context_window: 131072,
        max_output_tokens: 32768,
        description: {
          zh: '免费层 · 轻量开源权重模型；10 RPM / 100 次/天。',
          en: 'Free tier · lightweight open-weight model; 10 RPM / 100 requests per day.',
        },
      },
      {
        model_id: 'qwen/qwen3.8-27b',
        context_window: 131072,
        max_output_tokens: 32768,
        description: {
          zh: '免费层 · Qwen 开源模型，Preview 状态；10 RPM / 100 次/天。',
          en: 'Free tier · Qwen open model in preview; 10 RPM / 100 requests per day.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'cerebras',
    name: 'Cerebras',
    openai_enabled: true,
    openai_base_url: 'https://api.cerebras.ai/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'Cerebras Inference 的 OpenAI 兼容接口，提供免费层（有速率和 Token 限额，以控制台为准）。',
      en: 'Cerebras Inference OpenAI-compatible API with a free tier (rate and token limits per your console).',
    },
    key_url: 'https://cloud.cerebras.ai/',
    models_url: 'https://inference-docs.cerebras.ai/models/overview',
    free_models: [
      {
        model_id: 'gpt-oss-120b',
        context_window: 131072,
        max_output_tokens: 32768,
        description: {
          zh: '免费层 · GPT-OSS 120B，实际限额以控制台为准。',
          en: 'Free tier · GPT-OSS 120B; check the console for actual limits.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'nvidia',
    name: 'NVIDIA NIM',
    openai_enabled: true,
    openai_base_url: 'https://integrate.api.nvidia.com/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'NVIDIA NIM 托管 API，通过 NVIDIA 开发者计划免费用于开发测试（非生产授权），约 40 次/分钟。',
      en: 'NVIDIA NIM hosted API, free for prototyping through the NVIDIA Developer Program (not licensed for production), roughly 40 req/min.',
    },
    key_url: 'https://build.nvidia.com/',
    models_url: 'https://build.nvidia.com/models',
    free_models: [
      {
        model_id: 'openai/gpt-oss-120b',
        context_window: 131072,
        max_output_tokens: 32768,
        description: {
          zh: '开发免费 · GPT-OSS 120B 开源模型。',
          en: 'Free for development · GPT-OSS 120B open model.',
        },
      },
      {
        model_id: 'meta/llama-3.3-70b-instruct',
        context_window: 128000,
        max_output_tokens: 4096,
        description: {
          zh: '开发免费 · Llama 3.3 70B 指令模型。',
          en: 'Free for development · Llama 3.3 70B instruct model.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'modelscope',
    name: '魔搭 ModelScope',
    openai_enabled: true,
    openai_base_url: 'https://api-inference.modelscope.cn/v1',
    anthropic_enabled: true,
    anthropic_base_url: 'https://api-inference.modelscope.cn',
    description: {
      zh: '魔搭 API-Inference，支持 OpenAI 与 Anthropic 兼容接口。免费额度按“魔粒”每日发放（约 250 魔粒），按次扣费；模型 ID 必须填写带组织前缀的完整名称，需绑定阿里云并实名、验证邮箱。',
      en: 'ModelScope API-Inference with OpenAI- and Anthropic-compatible endpoints. Free daily quota is granted as "magic beans" (about 250/day) and charged per request; use the full model ID with its org prefix. Alibaba Cloud binding, real-name verification and email verification are required.',
    },
    key_url: 'https://modelscope.cn/my/myaccesstoken',
    models_url: 'https://modelscope.cn/models',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'volcengine',
    name: '火山方舟',
    openai_enabled: true,
    openai_base_url: 'https://ark.cn-beijing.volces.com/api/v3',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: '火山引擎方舟平台 OpenAI 兼容接口。模型 ID 通常为推理接入点 ID（ep-...）或平台指定的模型名称，新用户有赠送额度。',
      en: 'Volcengine Ark OpenAI-compatible API. Model IDs are usually inference endpoint IDs (ep-...) or platform model names; new users receive trial quota.',
    },
    key_url: 'https://console.volcengine.com/ark',
    models_url: 'https://www.volcengine.com/docs/82379',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'cloudflare',
    name: 'Cloudflare Workers AI',
    openai_enabled: true,
    openai_base_url: 'https://api.cloudflare.com/client/v4/accounts/{ACCOUNT_ID}/ai/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'Cloudflare Workers AI 的 OpenAI 兼容接口。请先把 BaseURL 中的 {ACCOUNT_ID} 替换为你的 Cloudflare 账号 ID，API Key 填 API Token。每日有免费额度。',
      en: 'Cloudflare Workers AI OpenAI-compatible API. Replace {ACCOUNT_ID} in the BaseURL with your Cloudflare account ID and use an API token as the key. A daily free allowance applies.',
    },
    key_url: 'https://dash.cloudflare.com/profile/api-tokens',
    models_url: 'https://developers.cloudflare.com/workers-ai/models/',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'ovh',
    name: 'OVH AI Endpoints',
    openai_enabled: true,
    openai_base_url: 'https://oai.endpoints.kepler.ai.cloud.ovh.net/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: 'OVHcloud AI Endpoints 的 OpenAI 兼容接口，部分模型可匿名调用（约 2 次/分钟），注册后有免费额度。',
      en: 'OVHcloud AI Endpoints OpenAI-compatible API. Some models allow anonymous access (about 2 req/min); a free tier is available after sign-up.',
    },
    key_url: 'https://www.ovhcloud.com/en/public-cloud/ai-endpoints/',
    models_url: 'https://www.ovhcloud.com/en/public-cloud/ai-endpoints/catalog/',
    free_models: [],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
  {
    id: 'ollama',
    name: '本地 Ollama / vLLM',
    openai_enabled: true,
    openai_base_url: 'http://localhost:11434/v1',
    anthropic_enabled: false,
    anthropic_base_url: '',
    description: {
      zh: '本地运行的 Ollama 或任意 OpenAI 兼容推理服务（vLLM、LM Studio 等），零调用成本。API Key 可填写任意非空字符串；若 eeRouter 运行在容器中，请把 localhost 改为宿主机可达地址。',
      en: 'Local Ollama or any OpenAI-compatible server (vLLM, LM Studio, etc.) with zero API cost. Any non-empty string works as the API key. If eeRouter runs in a container, replace localhost with a host reachable from it.',
    },
    key_url: 'https://ollama.com/',
    models_url: 'https://ollama.com/library',
    free_models: [
      {
        model_id: 'qwen3:8b',
        context_window: 40000,
        max_output_tokens: 8192,
        description: {
          zh: '本地免费 · 需先执行 ollama pull qwen3:8b。',
          en: 'Free locally · run "ollama pull qwen3:8b" first.',
        },
      },
      {
        model_id: 'llama3.1:8b',
        context_window: 131072,
        max_output_tokens: 4096,
        description: {
          zh: '本地免费 · 需先执行 ollama pull llama3.1:8b。',
          en: 'Free locally · run "ollama pull llama3.1:8b" first.',
        },
      },
    ],
    verified_at: TEMPLATES_VERIFIED_AT,
  },
]

/** Resolve localized template text for the active UI language, falling back to English. */
export function localizeTemplateText(text: LocalizedText): string {
  return text[locale.value] ?? text.en ?? text.zh ?? ''
}

function hostOf(raw: string | undefined): string {
  const s = (raw || '').trim()
  if (!s) return ''
  try {
    return new URL(s).hostname.toLowerCase()
  } catch {
    return ''
  }
}

/** Find the provider template whose endpoint host matches the given real account. */
export function matchProviderTemplate(account: {
  openai_base_url?: string
  anthropic_base_url?: string
}): ProviderTemplate | null {
  const hosts = new Set(
    [hostOf(account.openai_base_url), hostOf(account.anthropic_base_url)].filter(Boolean),
  )
  if (hosts.size === 0) return null
  for (const tpl of providerTemplates) {
    if (hostOf(tpl.openai_base_url) && hosts.has(hostOf(tpl.openai_base_url))) return tpl
    if (hostOf(tpl.anthropic_base_url) && hosts.has(hostOf(tpl.anthropic_base_url))) return tpl
  }
  return null
}
