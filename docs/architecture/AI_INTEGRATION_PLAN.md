# KAZI SuperApp — AI Integration Plan (সম্পূর্ণ AI আর্কিটেকচার)

**Gemini 2.0 Flash (Free Tier) → Claude API (Future Swap)**

> এই ডকুমেন্টে ৫১টি ব্লুপ্রিন্ট মডিউলের সকল AI ফিচারের সম্পূর্ণ ইন্টিগ্রেশন প্ল্যান — কোনটায় LLM API দরকার, কোনটা নিজে বানাবো, কোনটা থার্ড-পার্টি সার্ভিস।

---

## সূচিপত্র

1. [AI স্ট্র্যাটেজি ও তিন ক্যাটাগরি](#1-ai-স্ট্র্যাটেজি)
2. [Gemini 2.0 Flash ফ্রি টিয়ার — সীমা ও পরিকল্পনা](#2-gemini-ফ্রি-টিয়ার)
3. [Provider Interface Pattern (Gemini ↔ Claude Swap)](#3-provider-interface)
4. [ক্যাটাগরি ১: LLM API প্রয়োজন (Gemini/Claude)](#4-llm-api-ফিচার)
5. [ক্যাটাগরি ২: নিজে বানানো Go অ্যালগরিদম](#5-go-অ্যালগরিদম)
6. [ক্যাটাগরি ৩: থার্ড-পার্টি সার্ভিসেস](#6-থার্ড-পার্টি)
7. [ব্যাকএন্ড AI Module আর্কিটেকচার](#7-ব্যাকএন্ড-আর্কিটেকচার)
8. [ফ্রন্টেন্ড AI ইন্টিগ্রেশন](#8-ফ্রন্টেন্ড)
9. [ডেটা ফ্লো ও আর্কিটেকচার ডায়াগ্রাম](#9-ডেটা-ফ্লো)
10. [কস্ট অপটিমাইজেশন](#10-কস্ট-অপটিমাইজেশন)
11. [AI গভর্নেন্স ও মনিটরিং](#11-গভর্নেন্স)
12. [৫১ মডিউল AI ট্রেসিবিলিটি](#12-ট্রেসিবিলিটি)
13. [ফেজ রোলআউট](#13-রোলআউট)

---

## 1. AI স্ট্র্যাটেজি ও তিন ক্যাটাগরি {#1-ai-স্ট্র্যাটেজি}

KAZI SuperApp-এর AI ফিচারগুলো তিনটি ক্যাটাগরিতে ভাগ:

```
┌─────────────────────────────────────────────────────────────────┐
│                    KAZI AI Architecture                          │
├─────────────────────┬──────────────────────┬────────────────────┤
│  ক্যাটাগরি ১        │  ক্যাটাগরি ২          │  ক্যাটাগরি ৩       │
│  External LLM API   │  Self-Built Go       │  Third-Party       │
│  (Gemini/Claude)    │  Algorithms          │  Services          │
├─────────────────────┼──────────────────────┼────────────────────┤
│ • AI Chatbot        │ • Dispatch Engine    │ • SMS (Twilio)     │
│ • NLP Search        │ • Surge Pricing      │ • Push (FCM)       │
│ • Translation       │ • Recommendation     │ • Email (SES)      │
│ • Menu Generation   │ • Fraud Scoring      │ • Payment Gateway  │
│ • Review Summary    │ • ETA Prediction     │ • Map Tiles (OSM)  │
│ • Meal Planning     │ • Demand Forecast    │ • Geocoding        │
│ • NL BI Queries     │ • Route Optimization │ • WhatsApp API     │
│ • Content Gen       │ • Anomaly Detection  │ • Video (Twilio)   │
│ • Sentiment         │ • Churn Prediction   │ • KYC/KYB          │
│ • Voice-to-Text     │ • Personalization    │ • 3PL Courier APIs │
│                     │ • A/B Assignment     │                    │
├─────────────────────┼──────────────────────┼────────────────────┤
│ খরচ: Gemini Free    │ খরচ: ০ (নিজের কোড)   │ খরচ: প্রতি API কল │
│ ১৫০০ req/day        │ CPU/RAM only         │ Per-usage billing  │
└─────────────────────┴──────────────────────┴────────────────────┘
```

### কেন এই ভাগ?

- **ক্যাটাগরি ১** — যেসব কাজে ন্যাচারাল ল্যাঙ্গুয়েজ বুঝতে হয়, টেক্সট জেনারেট করতে হয়, বা কথোপকথন চালাতে হয় → LLM দরকার
- **ক্যাটাগরি ২** — যেসব কাজে ডেটা থেকে গণনা, স্কোরিং, রাউটিং বা প্যাটার্ন ম্যাচিং → নিজে Go-তে লিখলে দ্রুত, সস্তা, নির্ভরযোগ্য
- **ক্যাটাগরি ৩** — যেসব কাজ আমাদের বানানো সম্ভব না (SMS পাঠানো, পেমেন্ট প্রসেস, ভিডিও কল) → বাইরের সার্ভিস

---

## 2. Gemini 2.0 Flash ফ্রি টিয়ার — সীমা ও পরিকল্পনা {#2-gemini-ফ্রি-টিয়ার}

### Gemini 2.0 Flash Free Tier Limits

| প্যারামিটার | সীমা |
|-------------|------|
| **মডেল** | `gemini-2.0-flash` |
| **রিকোয়েস্ট/দিন** | ১,৫০০ |
| **রিকোয়েস্ট/মিনিট (RPM)** | ১৫ |
| **টোকেন/মিনিট (TPM)** | ১,০০০,০০০ |
| **ইনপুট কন্টেক্সট** | ১,০৪৮,৫৭৬ টোকেন |
| **আউটপুট** | ৮,১৯২ টোকেন/রিকোয়েস্ট |
| **মূল্য** | $0 (ফ্রি) |
| **গ্রাউন্ডিং** | Google Search grounding ✅ |
| **মাল্টিমোডাল** | Text + Image + Audio + Video ✅ |

### ১,৫০০ রিকোয়েস্ট/দিন — কিভাবে ব্যবহার করবো?

```
দৈনিক ১,৫০০ রিকোয়েস্ট বাজেট বিভাজন:

┌──────────────────────────────────────────────────────┐
│ AI Chatbot (Customer + Support)     │  500 req/day   │ 33%
│ NLP Search & Voice-to-Text          │  200 req/day   │ 13%
│ Translation (Menu/Chat)             │  150 req/day   │ 10%
│ Menu Description Generation         │  100 req/day   │  7%
│ Review Summary & Sentiment          │  100 req/day   │  7%
│ Meal Planning / Recipe-to-Cart      │  100 req/day   │  7%
│ Merchant AI Copilot                 │  100 req/day   │  7%
│ Admin NL BI Queries                 │   50 req/day   │  3%
│ Content Generation (Marketing)      │   50 req/day   │  3%
│ Anomaly Explanation                 │   50 req/day   │  3%
│ বাফার (আনএক্সপেক্টেড)              │  100 req/day   │  7%
├──────────────────────────────────────┼────────────────┤
│ মোট                                 │ 1,500 req/day  │
└──────────────────────────────────────┴────────────────┘
```

### কস্ট-সেভিং কৌশল

| কৌশল | বাস্তবায়ন | সেভিংস |
|-------|-----------|---------|
| **Response Caching** | Redis-এ AI রেসপন্স ক্যাশ (TTL: 1h-24h) | ~40% req save |
| **Batch Processing** | রিভিউ সামারি Asynq batch job-এ (১ কলে ১০টি রিভিউ) | ~80% req save |
| **Prompt Caching** | একই ধরনের প্রম্পট গ্রুপ করে একবার কল | ~30% req save |
| **Client-side Debounce** | সার্চে ৫০০ms debounce, চ্যাটে ব্যবহারকারী টাইপিং শেষ হলে | ~20% req save |
| **Fallback to Go** | সহজ কাজ (sentiment → keyword match, translation → cache hit) Go-তে | ~25% req save |
| **Rate Limiter** | প্রতি ইউজার ১০ AI req/day, প্রিমিয়ামে ৫০ | Prevents abuse |

**ক্যাশিং দিয়ে কার্যকর দৈনিক ক্যাপাসিটি: ~৩,০০০-৪,০০০ ইউনিক রিকোয়েস্ট সমপরিমাণ**

---

## 3. Provider Interface Pattern (Gemini ↔ Claude Swap) {#3-provider-interface}

### Go Interface Design

```go
// internal/ai/provider.go

package ai

import "context"

// AIProvider — সকল LLM provider এই interface implement করবে
type AIProvider interface {
    // Chat — একটি মেসেজ পাঠিয়ে রেসপন্স পাওয়া
    Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)

    // StreamChat — SSE/streaming response
    StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)

    // Translate — টেক্সট অনুবাদ
    Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error)

    // Summarize — টেক্সট সামারি
    Summarize(ctx context.Context, text string, maxTokens int) (string, error)

    // Sentiment — সেন্টিমেন্ট বিশ্লেষণ
    Sentiment(ctx context.Context, text string) (*SentimentResult, error)

    // GenerateContent — কন্টেন্ট জেনারেশন (মেনু, ব্যানার, ক্যাম্পেইন)
    GenerateContent(ctx context.Context, req ContentRequest) (string, error)

    // Embedding — টেক্সট এম্বেডিং (সিমিলারিটি সার্চ)
    Embedding(ctx context.Context, text string) ([]float32, error)

    // StructuredOutput — JSON ফরম্যাটে স্ট্রাকচার্ড আউটপুট
    StructuredOutput(ctx context.Context, req ChatRequest, schema any) (any, error)

    // ModelName — কোন মডেল ব্যবহার হচ্ছে
    ModelName() string
}

// ChatRequest — ইউনিভার্সাল চ্যাট রিকোয়েস্ট
type ChatRequest struct {
    Messages    []Message         // চ্যাট হিস্ট্রি
    SystemPrompt string           // সিস্টেম প্রম্পট
    MaxTokens   int               // সর্বোচ্চ আউটপুট টোকেন
    Temperature float64           // ক্রিয়েটিভিটি (0.0 - 1.0)
    Tools       []ToolDefinition  // ফাংশন কলিং টুলস
    Context     map[string]any    // অতিরিক্ত কন্টেক্সট (user profile, cart, etc.)
}

type Message struct {
    Role    string // "system", "user", "assistant"
    Content string
}

type ChatResponse struct {
    Content    string
    ToolCalls  []ToolCall
    TokensUsed TokenUsage
    Cached     bool   // ক্যাশ থেকে এসেছে কিনা
}

type StreamChunk struct {
    Content string
    Done    bool
    Error   error
}

type SentimentResult struct {
    Label      string  // "positive", "negative", "neutral"
    Confidence float64 // 0.0 - 1.0
}

type TokenUsage struct {
    PromptTokens     int
    CompletionTokens int
    TotalTokens      int
}
```

### Gemini Provider

```go
// internal/ai/gemini.go

package ai

import (
    "context"
    "google.golang.org/genai"
)

type GeminiProvider struct {
    client *genai.Client
    model  string // "gemini-2.0-flash"
}

func NewGeminiProvider(apiKey string) (*GeminiProvider, error) {
    client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
        APIKey: apiKey,
        Backend: genai.BackendGeminiAPI,
    })
    if err != nil {
        return nil, err
    }
    return &GeminiProvider{
        client: client,
        model:  "gemini-2.0-flash",
    }, nil
}

func (g *GeminiProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
    contents := make([]*genai.Content, 0, len(req.Messages))
    for _, msg := range req.Messages {
        contents = append(contents, &genai.Content{
            Role:  msg.Role,
            Parts: []*genai.Part{genai.NewPartFromText(msg.Content)},
        })
    }

    config := &genai.GenerateContentConfig{
        SystemInstruction: genai.NewContentFromText(req.SystemPrompt, ""),
        MaxOutputTokens:   int32(req.MaxTokens),
        Temperature:       genai.Ptr(float32(req.Temperature)),
    }

    resp, err := g.client.Models.GenerateContent(ctx, g.model, contents, config)
    if err != nil {
        return nil, err
    }

    return &ChatResponse{
        Content: resp.Text(),
        TokensUsed: TokenUsage{
            PromptTokens:     int(resp.UsageMetadata.PromptTokenCount),
            CompletionTokens: int(resp.UsageMetadata.CandidatesTokenCount),
            TotalTokens:      int(resp.UsageMetadata.TotalTokenCount),
        },
    }, nil
}

func (g *GeminiProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error) {
    ch := make(chan StreamChunk, 64)
    // Gemini streaming implementation
    go func() {
        defer close(ch)
        // ... stream chunks via g.client.Models.GenerateContentStream()
    }()
    return ch, nil
}

func (g *GeminiProvider) Translate(ctx context.Context, text, src, tgt string) (string, error) {
    prompt := fmt.Sprintf("Translate the following from %s to %s. Only output the translation:\n\n%s", src, tgt, text)
    resp, err := g.Chat(ctx, ChatRequest{
        Messages:    []Message{{Role: "user", Content: prompt}},
        MaxTokens:   1024,
        Temperature: 0.1,
    })
    if err != nil {
        return "", err
    }
    return resp.Content, nil
}

func (g *GeminiProvider) ModelName() string { return g.model }
```

### Claude Provider (ভবিষ্যতে)

```go
// internal/ai/claude.go

package ai

import "github.com/anthropics/anthropic-sdk-go"

type ClaudeProvider struct {
    client *anthropic.Client
    model  string // "claude-sonnet-5-5"
}

func NewClaudeProvider(apiKey string) (*ClaudeProvider, error) {
    client := anthropic.NewClient(anthropic.WithAPIKey(apiKey))
    return &ClaudeProvider{
        client: client,
        model:  "claude-sonnet-4-20250514",
    }, nil
}

func (c *ClaudeProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
    messages := make([]anthropic.MessageParam, 0, len(req.Messages))
    for _, msg := range req.Messages {
        messages = append(messages, anthropic.MessageParam{
            Role:    msg.Role,
            Content: anthropic.NewTextBlock(msg.Content),
        })
    }

    resp, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
        Model:     c.model,
        MaxTokens: int64(req.MaxTokens),
        System:    []anthropic.TextBlockParam{{Text: req.SystemPrompt}},
        Messages:  messages,
    })
    if err != nil {
        return nil, err
    }

    return &ChatResponse{
        Content: resp.Content[0].Text,
        TokensUsed: TokenUsage{
            PromptTokens:     int(resp.Usage.InputTokens),
            CompletionTokens: int(resp.Usage.OutputTokens),
            TotalTokens:      int(resp.Usage.InputTokens + resp.Usage.OutputTokens),
        },
    }, nil
}

func (c *ClaudeProvider) ModelName() string { return c.model }
```

### Provider Factory

```go
// internal/ai/factory.go

package ai

func NewProvider(cfg *config.Config) (AIProvider, error) {
    switch cfg.AIProvider {
    case "gemini":
        return NewGeminiProvider(cfg.GeminiAPIKey)
    case "claude":
        return NewClaudeProvider(cfg.ClaudeAPIKey)
    default:
        return NewGeminiProvider(cfg.GeminiAPIKey) // Default: Gemini free
    }
}
```

### Config (.env)

```env
# AI Provider Config
AI_PROVIDER=gemini              # gemini | claude
GEMINI_API_KEY=AIza...          # Gemini API Key (free tier)
CLAUDE_API_KEY=                  # Claude API Key (future)
AI_MAX_TOKENS=2048               # Default max output tokens
AI_TEMPERATURE=0.7               # Default temperature
AI_CACHE_TTL=3600                # Response cache TTL (seconds)
AI_RATE_LIMIT_PER_USER=10       # AI requests per user per day (free)
AI_RATE_LIMIT_PREMIUM=50        # AI requests for premium users
```

---

## 4. ক্যাটাগরি ১: LLM API প্রয়োজন (Gemini/Claude) {#4-llm-api-ফিচার}

এই ফিচারগুলোতে Gemini 2.0 Flash API কল হবে:

### 4.1 AI শপিং অ্যাসিস্ট্যান্ট (Module 14, 37)

**কি করে:** গ্রাহক বাংলায় বা ইংরেজিতে চ্যাট করে খাবার খুঁজতে পারে, মিল প্ল্যান করতে পারে, কার্টে যোগ করতে পারে।

```
User: "৫০০ টাকার মধ্যে ৪ জনের জন্য কাচ্চি কোথায় ভালো পাবো?"
AI: "কাচ্চি ভাই-তে ৪ জনের স্পেশাল প্যাকেজ আছে ৪৫০ টাকায়:
     • হাফ কাচ্চি x4 = ৪৫০৳
     • ডেলিভারি: ফ্রি (১.২ কিমি)
     [কার্টে যোগ করুন]"
```

**System Prompt:**
```
তুমি KAZI SuperApp-এর AI শপিং অ্যাসিস্ট্যান্ট। তোমার কাজ:
1. গ্রাহকের বাজেট ও পছন্দ বুঝে রেস্তোরাঁ ও খাবার সুপারিশ করো
2. বাংলায় উত্তর দাও (ইউজার ইংরেজিতে লিখলে ইংরেজিতে)
3. সবসময় দাম ও ডেলিভারি সময় উল্লেখ করো
4. [কার্টে যোগ করুন] বাটনের জন্য JSON tool call ব্যবহার করো

Available tools: search_restaurants, get_menu, add_to_cart, get_user_location
```

**Tool/Function Calling:**
```go
// AI can call backend functions via tool definitions
tools := []ToolDefinition{
    {
        Name:        "search_restaurants",
        Description: "Search nearby restaurants by cuisine or name",
        Parameters: map[string]any{
            "query": "string", "lat": "float", "lng": "float", "budget": "int",
        },
    },
    {
        Name:        "add_to_cart",
        Description: "Add items to user's cart",
        Parameters: map[string]any{
            "restaurant_id": "int", "items": "[]CartItem",
        },
    },
}
```

**দৈনিক বাজেট:** ~500 req/day

---

### 4.2 NLP সার্চ ও ভয়েস (Module 02)

**কি করে:** "কম তেলের বিরিয়ানি" বা "গরমে কিছু ঠাণ্ডা" টাইপ করলে semantic search।

```go
func (s *SearchService) NLPSearch(ctx context.Context, query string, location GeoPoint) ([]SearchResult, error) {
    // Step 1: LLM দিয়ে query intent ও entities extract করো
    resp, err := s.ai.StructuredOutput(ctx, ChatRequest{
        SystemPrompt: "Extract search intent from the user query. Return JSON.",
        Messages: []Message{{Role: "user", Content: query}},
    }, &SearchIntent{})

    // Step 2: Structured intent দিয়ে DB query
    // SearchIntent: { cuisine: "biryani", dietary: "low-oil", mood: "comfort" }
    return s.repo.Search(ctx, resp.Cuisine, resp.Dietary, location)
}

type SearchIntent struct {
    Cuisine    string   `json:"cuisine"`
    Dietary    []string `json:"dietary"`    // halal, vegan, low-oil
    PriceRange string   `json:"price_range"` // budget, mid, premium
    Mood       string   `json:"mood"`        // comfort, healthy, quick
    ItemType   string   `json:"item_type"`   // food, grocery, pharmacy
}
```

**দৈনিক বাজেট:** ~200 req/day (ক্যাশিং দিয়ে কমানো — একই query ক্যাশ)

---

### 4.3 অনুবাদ (Module 01)

**কি করে:** মেনু, চ্যাট মেসেজ, রিভিউ ইংরেজি↔বাংলা অনুবাদ।

```go
func (s *TranslationService) TranslateMenu(ctx context.Context, menuItems []MenuItem) error {
    // Batch: ১০টি আইটেম একবারে অনুবাদ (1 API call, not 10)
    batch := buildTranslationBatch(menuItems)
    translated, err := s.ai.Translate(ctx, batch, "en", "bn")
    // Parse and update DB
}
```

**কৌশল:**
- মেনু অনুবাদ ক্যাশ করা (Redis, TTL: 7 days) — একবার অনুবাদ হলে আবার কল নয়
- ব্যাচ প্রসেসিং — ১ কলে ১০-২০টি আইটেম
- **দৈনিক বাজেট:** ~150 req/day

---

### 4.4 মেনু ডিসক্রিপশন জেনারেশন (Module 03, 15)

**কি করে:** মার্চেন্ট শুধু আইটেমের নাম দেয়, AI নজরকাড়া ডিসক্রিপশন লিখে দেয়।

```
Input:  "কাচ্চি বিরিয়ানি"
Output: "খাঁটি বাসমতি চালে রান্না করা ঐতিহ্যবাহী ঢাকাই কাচ্চি বিরিয়ানি।
         সুগন্ধি মশলায় জ্বাল দেওয়া নরম গরুর মাংস, আলু ও জাফরানের ছোঁয়ায়
         অনন্য স্বাদ। সাথে বোরহানি ও সালাদ।"
```

**দৈনিক বাজেট:** ~100 req/day (Asynq background job)

---

### 4.5 রিভিউ সামারি ও সেন্টিমেন্ট (Module 26)

**কি করে:** রেস্তোরাঁর ১০০+ রিভিউ থেকে ২-৩ লাইনের সামারি ও সেন্টিমেন্ট স্কোর।

```go
func (s *ReviewService) GenerateSummary(ctx context.Context, restaurantID uint) (*ReviewSummary, error) {
    reviews, _ := s.repo.GetRecentReviews(restaurantID, 50)
    reviewTexts := joinReviewTexts(reviews)

    summary, err := s.ai.Summarize(ctx, reviewTexts, 200)
    sentiment, err := s.ai.Sentiment(ctx, reviewTexts)

    return &ReviewSummary{
        Summary:   summary,
        Sentiment: sentiment.Label,
        Score:     sentiment.Confidence,
    }, nil
}
```

**কৌশল:** Asynq ব্যাচ job — প্রতিদিন রাত ৩টায় সব রেস্তোরাঁর রিভিউ সামারি আপডেট (১ কলে ৫০ রিভিউ)
**দৈনিক বাজেট:** ~100 req/day

---

### 4.6 মিল প্ল্যানিং / রেসিপি-টু-কার্ট (Module 14)

```
User: "আজ ইফতারে কি বানাবো? ৪ জন, বাজেট ৮০০ টাকা"
AI: "ইফতার প্ল্যান:
     🌙 পেঁয়াজু ও বেগুনি (ঘরে বানানো) — উপকরণ তালিকা
     🥤 রুহ আফজা শরবত
     🍖 চিকেন ফ্রাই (Chillox থেকে অর্ডার — ৩৫০৳)
     🍚 খিচুড়ি প্যাকেজ (কাচ্চি ভাই — ৪৫০৳)
     মোট: ৮০০৳
     [সব কার্টে যোগ করুন]"
```

**দৈনিক বাজেট:** ~100 req/day

---

### 4.7 মার্চেন্ট AI কো-পাইলট (Module 37)

```
Merchant: "গত সপ্তাহে কোন আইটেমের বিক্রি কমেছে?"
AI: "গত ৭ দিনে ৩টি আইটেমের বিক্রি ২৫%+ কমেছে:
     1. ভেজ মোমো — ৪৫→৩২ অর্ডার (-29%)
     2. চকলেট কেক — ২৮→১৮ অর্ডার (-36%)
     3. ফ্রেঞ্চ ফ্রাই — ৬০→৪৮ অর্ডার (-20%)
     সুপারিশ: চকলেট কেক-এ ১৫% ডিসকাউন্ট চালু করলে ভালো হতে পারে।"
```

**দৈনিক বাজেট:** ~100 req/day

---

### 4.8 AI কাস্টমার সাপোর্ট চ্যাটবট (Module 18)

```go
// System prompt includes order context
systemPrompt := fmt.Sprintf(`তুমি KAZI-এর কাস্টমার সাপোর্ট বট।
গ্রাহকের নাম: %s
সাম্প্রতিক অর্ডার: #%d (স্ট্যাটাস: %s)
সমস্যা সমাধানে সাহায্য করো। জটিল হলে মানব এজেন্টে ট্রান্সফার করো।
Available tools: get_order_status, initiate_refund, escalate_to_human`, 
    user.FullName, order.ID, order.Status)
```

**দৈনিক বাজেট:** chatbot রিকোয়েস্টের সাথে শেয়ার্ড (500 req/day pool)

---

### 4.9 NL BI / অ্যাডমিন AI Insights (Module 24)

```
Admin: "গত মাসে কোন এলাকায় সবচেয়ে বেশি অর্ডার ক্যান্সেল হয়েছে?"
AI: → SQL query জেনারেট → execute → ফলাফল ব্যাখ্যা
```

```go
func (s *AnalyticsAI) NLQuery(ctx context.Context, question string) (*AnalyticsResult, error) {
    // Step 1: NL → SQL (with schema context)
    sqlResp, err := s.ai.StructuredOutput(ctx, ChatRequest{
        SystemPrompt: buildSchemaContext(), // table schemas as context
        Messages: []Message{{Role: "user", Content: question}},
    }, &SQLQuery{})

    // Step 2: Execute (read-only, with timeout)
    rows, err := s.db.Raw(sqlResp.SQL).Rows()

    // Step 3: AI explains the result
    explanation, err := s.ai.Chat(ctx, ChatRequest{
        Messages: []Message{
            {Role: "user", Content: fmt.Sprintf("Question: %s\nData: %v\nExplain in Bengali.", question, rows)},
        },
    })

    return &AnalyticsResult{SQL: sqlResp.SQL, Data: rows, Explanation: explanation.Content}, nil
}
```

**দৈনিক বাজেট:** ~50 req/day (অ্যাডমিন only)

---

### 4.10 কন্টেন্ট জেনারেশন (Module 15)

- প্রমোশনাল ব্যানার কপি
- পুশ নোটিফিকেশন টেক্সট
- ক্যাম্পেইন ডিসক্রিপশন

**দৈনিক বাজেট:** ~50 req/day (Asynq background)

---

## 5. ক্যাটাগরি ২: নিজে বানানো Go অ্যালগরিদম {#5-go-অ্যালগরিদম}

এই ফিচারগুলোতে **কোনো LLM API কল নয়** — নিজের Go কোডে বানাবো:

### 5.1 ডিসপ্যাচ ইঞ্জিন (Module 05)

```go
// internal/modules/dispatch/engine.go

type DispatchEngine struct {
    redis  *database.RedisClient
    db     *gorm.DB
}

func (e *DispatchEngine) FindBestRider(ctx context.Context, order *Order) (*Rider, error) {
    // Step 1: Redis GEO — ৫ কিমি radius-এ active riders খুঁজো
    nearbyRiders, _ := e.redis.GeoSearchNearbyRiders(ctx, order.PickupLat, order.PickupLng, 5.0)

    // Step 2: Score each rider
    scored := make([]ScoredRider, 0, len(nearbyRiders))
    for _, r := range nearbyRiders {
        score := e.calculateScore(r, order)
        scored = append(scored, ScoredRider{Rider: r, Score: score})
    }

    // Step 3: Sort by score (highest first)
    sort.Slice(scored, func(i, j int) bool { return scored[i].Score > scored[j].Score })

    return &scored[0].Rider, nil
}

func (e *DispatchEngine) calculateScore(rider RiderGeo, order *Order) float64 {
    // Multi-factor scoring:
    distScore := 1.0 / (1.0 + rider.Distance)     // কাছে = বেশি স্কোর
    ratingScore := rider.Rating / 5.0                // ৫.০ এ normalize
    acceptRate := rider.AcceptanceRate               // গ্রহণ হার
    activeOrders := 1.0 / float64(1+rider.Active)   // কম active = বেশি স্কোর
    vehicleMatch := vehicleScore(rider.Vehicle, order.OrderType)

    return (distScore * 0.35) + (ratingScore * 0.20) + (acceptRate * 0.20) +
           (activeOrders * 0.15) + (vehicleMatch * 0.10)
}
```

**কেন LLM নয়:** গণনামূলক কাজ — প্রতি সেকেন্ডে হাজারো ডিসপ্যাচ হবে, LLM latency ও cost সহ্য হবে না।

---

### 5.2 সার্জ প্রাইসিং (Module 23)

```go
// internal/modules/pricing/surge.go

func (s *SurgeEngine) CalculateSurge(ctx context.Context, zoneID uint) float64 {
    // Factor 1: Demand/Supply ratio
    activeOrders := s.redis.GetZoneActiveOrders(ctx, zoneID)
    availableRiders := s.redis.GetZoneAvailableRiders(ctx, zoneID)
    dsRatio := float64(activeOrders) / math.Max(float64(availableRiders), 1)

    // Factor 2: Time of day
    hour := time.Now().Hour()
    timeFactor := s.getTimeFactor(hour) // lunch/dinner peak = higher

    // Factor 3: Weather (simple rule-based)
    weatherFactor := s.getWeatherFactor(zoneID) // rain = 1.3x

    // Surge multiplier (capped at 2.5x)
    surge := math.Min(dsRatio * timeFactor * weatherFactor, 2.5)
    return math.Max(surge, 1.0)
}
```

---

### 5.3 রেকমেন্ডেশন ইঞ্জিন (Module 13)

```go
// internal/modules/recommendation/engine.go

func (r *RecommendationEngine) PersonalizedFeed(ctx context.Context, userID uint, location GeoPoint) ([]Restaurant, error) {
    // Step 1: User preferences from order history
    prefs, _ := r.getUserPreferences(ctx, userID)
    // { cuisines: ["biryani", "burger"], avgSpend: 350, peakTime: "dinner", dietary: ["halal"] }

    // Step 2: Collaborative filtering — similar users' top picks
    similarUsers := r.findSimilarUsers(ctx, userID, prefs)
    cfPicks := r.getTopPicksFromUsers(ctx, similarUsers)

    // Step 3: Content-based — match user prefs to restaurant attributes
    cbPicks := r.matchRestaurants(ctx, prefs, location)

    // Step 4: Hybrid merge + diversity injection
    merged := r.hybridMerge(cfPicks, cbPicks, 0.6, 0.4)
    diversified := r.injectDiversity(merged) // cuisine variety guarantee

    return diversified, nil
}
```

**কেন LLM নয়:** রেকমেন্ডেশন = ডেটা pattern matching → Go-তে মিলিসেকেন্ডে হবে, LLM-এ সেকেন্ড লাগবে।

---

### 5.4 ETA প্রেডিকশন (Module 05)

```go
func (e *ETAEngine) PredictETA(ctx context.Context, pickup, dropoff GeoPoint) ETAPrediction {
    distance := haversine(pickup, dropoff)
    baseTravelTime := distance / AVG_SPEED_KMPH * 60 // minutes

    // Adjustments
    trafficFactor := e.getTrafficFactor(ctx, pickup, time.Now())  // 1.0 - 2.0
    weatherFactor := e.getWeatherFactor(ctx, pickup)               // 1.0 - 1.5
    prepTime := e.getAvgPrepTime(ctx, pickup)                      // restaurant avg

    totalMinutes := prepTime + (baseTravelTime * trafficFactor * weatherFactor)

    return ETAPrediction{
        MinMinutes: int(totalMinutes * 0.85),
        MaxMinutes: int(totalMinutes * 1.15),
        BestEstimate: int(totalMinutes),
    }
}
```

---

### 5.5 ফ্রড স্কোরিং (Module 19)

```go
func (f *FraudEngine) ScoreTransaction(ctx context.Context, tx *Transaction, user *User) FraudScore {
    score := 0.0

    // Rule 1: New account + high value
    if user.CreatedAt.After(time.Now().Add(-24*time.Hour)) && tx.Amount > 5000 {
        score += 0.3
    }

    // Rule 2: Multiple addresses in short time
    recentAddresses := f.getRecentAddressCount(ctx, user.ID, 1*time.Hour)
    if recentAddresses > 3 { score += 0.2 }

    // Rule 3: Velocity check — orders per hour
    recentOrders := f.getRecentOrderCount(ctx, user.ID, 1*time.Hour)
    if recentOrders > 5 { score += 0.25 }

    // Rule 4: Device fingerprint mismatch
    if f.isNewDevice(ctx, user.ID, tx.DeviceID) { score += 0.15 }

    // Rule 5: Geo anomaly — order from different city than usual
    if f.isGeoAnomaly(ctx, user.ID, tx.Lat, tx.Lng) { score += 0.2 }

    return FraudScore{Score: math.Min(score, 1.0), Action: f.decideAction(score)}
}
```

---

### 5.6 অন্যান্য Self-Built অ্যালগরিদম

| অ্যালগরিদম | মডিউল | ডিজাইন |
|-------------|--------|--------|
| **Demand Forecasting** | M05 | Time-series (weighted moving average + hourly/weekly seasonality) |
| **Route Optimization** | M05 | Nearest-neighbor TSP heuristic for multi-stop |
| **Anomaly Detection** | M22 | Z-score on order volume, cancel rate, latency — threshold alerting |
| **Churn Prediction** | M11, M15 | Rule-based: no order > 14 days + declining frequency |
| **A/B Test Assignment** | M25 | Consistent hashing on user_id → deterministic bucket |
| **Personalized Home** | M13 | Time-of-day + past orders + location → weighted feed |
| **Auto-savings Finder** | M02 | Loop through active coupons → find max discount for cart |
| **Loyalty Tier Calc** | M11 | Point thresholds: Bronze(0) → Silver(500) → Gold(2000) → Diamond(5000) |
| **AI Send-time Opt** | M12 | Per-user historical open-rate by hour → pick best slot |

---

## 6. ক্যাটাগরি ৩: থার্ড-পার্টি সার্ভিসেস {#6-থার্ড-পার্টি}

| সার্ভিস | প্রোভাইডার | মডিউল | ব্যবহার |
|---------|-----------|--------|---------|
| **SMS** | Twilio / BulkSMS BD | M12 | OTP, নোটিফিকেশন |
| **Push Notification** | Firebase Cloud Messaging (FCM) | M12 | মোবাইল পুশ |
| **Email** | AWS SES / Resend | M12 | ট্রানজ্যাকশনাল ইমেইল |
| **WhatsApp** | WhatsApp Business API | M12 | অর্ডার আপডেট |
| **Payment Gateway** | bKash / Nagad / SSLCommerz | M08 | পেমেন্ট প্রসেসিং |
| **Map Tiles** | OpenStreetMap (free) | M01, M02 | ম্যাপ ডিসপ্লে |
| **Geocoding** | Nominatim (OSM, free) / Google Maps | M02 | ঠিকানা → lat/lng |
| **Video Call** | Twilio Video / Daily.co | M50 | টেলিহেলথ |
| **3PL Courier** | Steadfast / Pathao / RedX API | M04, M40 | কুরিয়ার ডেলিভারি |
| **KYC/KYB** | Porichoy (Bangladesh) | M03, M31 | NID/TIN ভেরিফিকেশন |
| **Weather** | OpenWeatherMap (free tier) | M05, M23 | আবহাওয়া ডেটা |

### Integration Pattern

```go
// internal/shared/provider/sms.go
type SMSProvider interface {
    Send(ctx context.Context, to, message string) error
}

type TwilioSMS struct { /* ... */ }
type BulkSMSBD struct { /* ... */ }

// Factory — env-based switching
func NewSMSProvider(cfg *config.Config) SMSProvider {
    switch cfg.SMSProvider {
    case "twilio": return NewTwilioSMS(cfg.TwilioSID, cfg.TwilioToken)
    case "bulksms": return NewBulkSMSBD(cfg.BulkSMSKey)
    default: return NewTwilioSMS(cfg.TwilioSID, cfg.TwilioToken)
    }
}
```

---

## 7. ব্যাকএন্ড AI Module আর্কিটেকচার {#7-ব্যাকএন্ড-আর্কিটেকচার}

### ফাইল স্ট্রাকচার

```
backend/internal/
├── ai/                          # AI Provider Layer
│   ├── provider.go              # AIProvider interface + types
│   ├── gemini.go                # GeminiProvider implementation
│   ├── claude.go                # ClaudeProvider (future)
│   ├── factory.go               # NewProvider(cfg) factory
│   ├── cache.go                 # AI response caching (Redis)
│   ├── ratelimit.go             # Per-user AI rate limiting
│   ├── prompts/                 # System prompts (Go templates)
│   │   ├── shopping_assistant.go
│   │   ├── customer_support.go
│   │   ├── merchant_copilot.go
│   │   ├── menu_generator.go
│   │   ├── review_summary.go
│   │   ├── nlp_search.go
│   │   ├── nl_bi_query.go
│   │   └── translation.go
│   └── tools/                   # Function calling tool definitions
│       ├── restaurant_tools.go
│       ├── cart_tools.go
│       ├── order_tools.go
│       └── analytics_tools.go
│
├── modules/
│   ├── dispatch/                # Self-built: Dispatch Engine (M05)
│   │   ├── model.go
│   │   ├── engine.go            # FindBestRider, scoring
│   │   ├── service.go
│   │   └── handler.go
│   ├── pricing/                 # Self-built: Surge Pricing (M23)
│   │   ├── surge.go             # SurgeEngine
│   │   └── handler.go
│   ├── recommendation/          # Self-built: Recommendation (M13)
│   │   ├── engine.go            # Collaborative + Content-based
│   │   └── handler.go
│   ├── fraud/                   # Self-built: Fraud Scoring (M19)
│   │   ├── engine.go
│   │   └── handler.go
│   └── chat/                    # LLM-powered: AI Chat (M14, M18)
│       ├── model.go
│       ├── service.go           # Uses ai.AIProvider
│       └── handler.go
```

### AI Service Layer

```go
// internal/modules/chat/service.go

type AIChatService struct {
    ai       ai.AIProvider
    cache    *ai.AICache
    limiter  *ai.AIRateLimiter
    orderSvc *order.OrderService
    restSvc  *restaurant.RestaurantService
}

func (s *AIChatService) HandleMessage(ctx context.Context, userID uint, msg string) (*ChatResponse, error) {
    // Step 1: Rate limit check
    if !s.limiter.Allow(ctx, userID) {
        return nil, ErrDailyLimitExceeded
    }

    // Step 2: Check cache (similar questions)
    cached, err := s.cache.Get(ctx, msg)
    if err == nil && cached != nil {
        return cached, nil
    }

    // Step 3: Build context (user profile, recent orders, cart)
    context := s.buildUserContext(ctx, userID)

    // Step 4: Call AI provider
    resp, err := s.ai.Chat(ctx, ai.ChatRequest{
        SystemPrompt: prompts.ShoppingAssistant(context),
        Messages: []ai.Message{{Role: "user", Content: msg}},
        MaxTokens:   1024,
        Temperature: 0.7,
        Tools:       tools.RestaurantTools(),
    })

    // Step 5: Handle tool calls (if AI wants to search/add to cart)
    if len(resp.ToolCalls) > 0 {
        resp = s.executeToolCalls(ctx, resp, userID)
    }

    // Step 6: Cache response
    s.cache.Set(ctx, msg, resp, 1*time.Hour)

    // Step 7: Log usage for monitoring
    s.logUsage(ctx, userID, resp.TokensUsed)

    return resp, nil
}
```

### API Routes (AI)

```go
// AI routes in main router
r.Route("/ai", func(r chi.Router) {
    r.Use(middleware.Auth)
    r.Use(middleware.AIRateLimit)

    r.Post("/chat",          aiHandler.Chat)           // M14, M18 — chatbot
    r.Post("/chat/stream",   aiHandler.StreamChat)     // M14 — streaming response
    r.Post("/search/nlp",    aiHandler.NLPSearch)      // M02 — NLP search
    r.Post("/translate",     aiHandler.Translate)       // M01 — translation
    r.Post("/meal-plan",     aiHandler.MealPlan)        // M14 — recipe-to-cart
    r.Post("/review-summary",aiHandler.ReviewSummary)   // M26 — review summary

    // Merchant AI
    r.Route("/merchant", func(r chi.Router) {
        r.Use(middleware.RequireRole("MERCHANT"))
        r.Post("/copilot",     aiHandler.MerchantCopilot)    // M37
        r.Post("/menu-gen",    aiHandler.GenerateMenuDesc)   // M03
    })

    // Admin AI
    r.Route("/admin", func(r chi.Router) {
        r.Use(middleware.RequireRole("ADMIN"))
        r.Post("/nl-query",    aiHandler.NLBIQuery)          // M24
        r.Post("/content-gen", aiHandler.GenerateContent)    // M15
    })
})
```

---

## 8. ফ্রন্টেন্ড AI ইন্টিগ্রেশন {#8-ফ্রন্টেন্ড}

### AI Chat Widget (সব পেজে ফ্লোটিং)

```svelte
<!-- lib/components/ai/chat-widget.svelte -->
<script lang="ts">
  import { aiChat } from '$lib/stores/ai-chat.svelte';
  import ChatMessage from './chat-message.svelte';

  let inputText = $state('');

  async function sendMessage() {
    if (!inputText.trim()) return;
    aiChat.addMessage({ role: 'user', content: inputText });
    inputText = '';
    aiChat.isTyping = true;

    // Stream response via SSE
    const response = await fetch('/api/ai/stream', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ message: inputText, context: aiChat.context })
    });

    const reader = response.body?.getReader();
    let assistantMsg = '';
    while (true) {
      const { done, value } = await reader!.read();
      if (done) break;
      const chunk = new TextDecoder().decode(value);
      assistantMsg += parseSSE(chunk);
      aiChat.updateLastAssistant(assistantMsg);
    }
    aiChat.isTyping = false;
  }
</script>

<!-- Floating chat bubble (bottom-right) -->
{#if aiChat.isOpen}
  <div class="fixed bottom-20 right-5 w-96 h-[500px] bg-white rounded-2xl shadow-2xl border z-50">
    <!-- Chat messages -->
    <!-- Input bar -->
  </div>
{/if}

<button onclick={() => aiChat.isOpen = !aiChat.isOpen}
  class="fixed bottom-5 right-5 w-14 h-14 rounded-full bg-[#5B4DFF] text-white shadow-xl z-50">
  <!-- AI icon -->
</button>
```

### SvelteKit AI Proxy Route

```typescript
// routes/api/ai/stream/+server.ts
import { GEMINI_API_KEY, AI_PROVIDER } from '$env/static/private';

export async function POST({ request, locals }) {
  const { message, context } = await request.json();

  // Backend AI endpoint call (Go backend handles provider logic)
  const backendResponse = await fetch('http://backend:8000/api/v1/ai/chat/stream', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${locals.token}`
    },
    body: JSON.stringify({ message, context })
  });

  // Proxy the SSE stream to client
  return new Response(backendResponse.body, {
    headers: { 'Content-Type': 'text/event-stream' }
  });
}
```

---

## 9. ডেটা ফ্লো ও আর্কিটেকচার ডায়াগ্রাম {#9-ডেটা-ফ্লো}

### সম্পূর্ণ AI Data Flow

```
                          ┌─────────────────────────────────────┐
                          │         KAZI AI Architecture          │
                          └─────────────┬───────────────────────┘
                                        │
              ┌─────────────────────────┼─────────────────────────┐
              │                         │                         │
    ┌─────────▼─────────┐   ┌──────────▼──────────┐   ┌─────────▼─────────┐
    │  Category 1: LLM   │   │ Category 2: Go Algo  │   │ Category 3: 3rd   │
    │  (Gemini/Claude)   │   │ (Self-Built)         │   │ Party Services    │
    └────────┬──────────┘   └──────────┬──────────┘   └─────────┬─────────┘
             │                         │                         │
    ┌────────▼──────────┐   ┌──────────▼──────────┐   ┌─────────▼─────────┐
    │  ai/provider.go    │   │ modules/dispatch/    │   │ shared/provider/   │
    │  ┌──────────────┐  │   │ modules/pricing/     │   │ sms.go            │
    │  │ AIProvider   │  │   │ modules/recommend/   │   │ push.go           │
    │  │ interface    │  │   │ modules/fraud/       │   │ email.go          │
    │  └──────┬───────┘  │   │ modules/eta/         │   │ payment.go        │
    │         │          │   └──────────────────────┘   │ courier.go        │
    │  ┌──────▼───────┐  │                              └───────────────────┘
    │  │GeminiProvider│  │
    │  └──────┬───────┘  │
    │         │(future)  │
    │  ┌──────▼───────┐  │
    │  │ClaudeProvider│  │
    │  └──────────────┘  │
    └───────────────────┘
             │
    ┌────────▼──────────┐
    │   ai/cache.go      │  Redis: AI response cache
    │   ai/ratelimit.go  │  Per-user daily limits
    │   ai/prompts/      │  System prompt templates
    │   ai/tools/        │  Function calling definitions
    └───────────────────┘
```

### রিকোয়েস্ট ফ্লো (AI Chat Example)

```
Browser                  SvelteKit             Go Backend              Gemini API
   │                        │                      │                       │
   │ POST /api/ai/stream    │                      │                       │
   │───────────────────────►│                      │                       │
   │                        │ POST /ai/chat/stream │                       │
   │                        │─────────────────────►│                       │
   │                        │                      │ Rate limit check ✓    │
   │                        │                      │ Cache check (miss)    │
   │                        │                      │ Build system prompt   │
   │                        │                      │ Build tool defs       │
   │                        │                      │                       │
   │                        │                      │ POST /v1beta/models/  │
   │                        │                      │  generateContent      │
   │                        │                      │──────────────────────►│
   │                        │                      │                       │
   │                        │                      │◄─ stream chunks ──────│
   │                        │                      │                       │
   │                        │                      │ Tool call detected:   │
   │                        │                      │ search_restaurants()  │
   │                        │                      │ → Execute locally     │
   │                        │                      │ → Feed result back    │
   │                        │                      │──────────────────────►│
   │                        │                      │◄─ final response ─────│
   │                        │                      │                       │
   │                        │◄── SSE stream ───────│ Cache response        │
   │◄── SSE stream ─────────│                      │ Log usage             │
   │                        │                      │                       │
```

---

## 10. কস্ট অপটিমাইজেশন {#10-কস্ট-অপটিমাইজেশন}

### Phase 1: Gemini Free (১,৫০০ req/day)

| কৌশল | বিবরণ | সেভিংস |
|-------|--------|---------|
| **Response Cache** | Redis-এ ক্যাশ (exact match + semantic similarity) | ৩০-৪০% |
| **Batch Jobs** | Review summary, translation → Asynq batch (off-peak hours) | ৫০% |
| **Prompt Optimization** | ছোট, focused prompts → কম টোকেন → দ্রুত response | ২০% |
| **Go Fallbacks** | সহজ sentiment, keyword extraction → Go regex/rules | ২৫% |
| **User Rate Limit** | Free: ১০ AI/day, Prime: ৫০ AI/day | Prevents abuse |
| **Deduplication** | একই প্রশ্ন ১ ঘণ্টার মধ্যে আবার আসলে ক্যাশ থেকে | ১৫% |

### Phase 2: Scaling (যখন ১,৫০০ req/day যথেষ্ট নয়)

| অপশন | খরচ | ক্যাপাসিটি |
|-------|------|-----------|
| Gemini 2.0 Flash (Pay-as-you-go) | $0.10/1M input, $0.40/1M output | Unlimited |
| Claude Sonnet | $3/1M input, $15/1M output | Unlimited |
| Claude Haiku | $0.25/1M input, $1.25/1M output | Unlimited (সস্তা) |
| Self-hosted open model (Ollama) | GPU cost only | Full control |

### মাসিক খরচ প্রজেকশন

```
Phase 1 (Gemini Free):     $0/month    → ১,৫০০ req/day
Phase 2 (Gemini Paid):     ~$5-15/month → ৫০,০০০ req/day
Phase 3 (Claude Haiku):    ~$20-50/month → ১০০,০০০ req/day
Phase 4 (Claude Sonnet):   ~$100-300/month → Advanced features
```

---

## 11. AI গভর্নেন্স ও মনিটরিং (Module 38) {#11-গভর্নেন্স}

### মনিটরিং ড্যাশবোর্ড (`/admin/ai-governance`)

| মেট্রিক | ট্র্যাকিং |
|---------|-----------|
| Daily API calls | Total, per-feature, per-user breakdown |
| Token usage | Input/output tokens per request |
| Response time | P50, P95, P99 latency |
| Cache hit rate | % requests served from cache |
| Error rate | API failures, timeouts, rate limits |
| Cost tracking | Daily/monthly cost projection |
| Content safety | Flagged responses count |

### গভর্নেন্স নীতি

```go
// internal/ai/governance.go

type AIGovernance struct {
    maxSpendPerDay   float64  // $0 for free tier
    maxTokensPerReq  int      // 2048
    blockedTopics    []string // ["violence", "adult", "political"]
    requireHumanFor  []string // ["refund > 5000", "account deletion"]
    auditLogEnabled  bool     // true — সব AI কল লগ
}

// Content Safety Filter
func (g *AIGovernance) FilterResponse(resp *ChatResponse) (*ChatResponse, error) {
    // Check for blocked content
    for _, topic := range g.blockedTopics {
        if containsTopic(resp.Content, topic) {
            return safeResponse("এই বিষয়ে আমি সাহায্য করতে পারবো না।"), nil
        }
    }
    return resp, nil
}

// Human Override — জটিল সিদ্ধান্তে মানুষের অনুমোদন
func (g *AIGovernance) RequiresHumanApproval(action string, amount float64) bool {
    if action == "refund" && amount > 5000 { return true }
    if action == "account_delete" { return true }
    return false
}
```

### Audit Trail

```go
// প্রতিটি AI কলের সম্পূর্ণ লগ
type AIAuditLog struct {
    ID          uint      `gorm:"primaryKey"`
    UserID      uint
    Feature     string    // "chatbot", "nlp_search", "review_summary"
    Provider    string    // "gemini", "claude"
    Model       string    // "gemini-2.0-flash"
    InputTokens int
    OutputTokens int
    Latency     int       // milliseconds
    Cached      bool
    Error       string
    CreatedAt   time.Time
}
```

---

## 12. ৫১ মডিউল AI ট্রেসিবিলিটি {#12-ট্রেসিবিলিটি}

### AI-ট্যাগড মডিউল (২৩টি) — সম্পূর্ণ ম্যাপিং

| # | মডিউল | AI ক্যাটাগরি | বাস্তবায়ন |
|---|--------|-------------|-----------|
| M01 | Global Super-App — Language Detection, Catalogue Translation, Chat Translation | ১ (LLM) | `ai.Translate()`, auto-detect via Gemini |
| M02 | Customer — NLP/Semantic/Voice/Visual Search, Contextual Search, AI ETA | ১ (LLM) + ২ (Go) | NLP: Gemini, ETA: Go algorithm |
| M03 | Merchant — AI Menu Optimization & Description Generation | ১ (LLM) | `ai.GenerateContent()` for menu descriptions |
| M04 | Driver — AI Demand Heatmaps | ২ (Go) | Go: aggregate order data → heatmap grid |
| M05 | AI Predictive Logistics — Forecasting, Dispatch, Routing, ETA | ২ (Go) | dispatch engine, ETA engine, route optimizer |
| M10 | Promotions — AI Campaign Optimization, Anti-fraud Rules | ২ (Go) | Go: rule-based optimization + fraud scoring |
| M12 | Notifications — AI Send-time Optimization | ২ (Go) | Go: per-user open-rate analysis |
| M13 | AI Customer Intelligence — Taste/Budget/Time Learning, Dynamic Homepage, Next Best Action | ২ (Go) | recommendation engine, personalization |
| M14 | AI Shopping — Conversational AI, Recipe-to-cart, Meal Planner, Autonomous Purchasing | ১ (LLM) | Gemini with function calling (tools) |
| M15 | AI Marketing — Campaign Builder, Audience Segmentation, Content Generation | ১ (LLM) + ২ (Go) | Content: Gemini, Segmentation: Go |
| M18 | AI Customer Support — Multi-lingual Chatbot, Proactive Support | ১ (LLM) | Gemini chatbot with order context |
| M19 | Trust & Fraud — Payment/Account Protection, Fake Review Detection, GPS Spoofing | ２ (Go) | fraud scoring engine, rule-based detection |
| M22 | Operations — Marketplace Anomaly Detection | ２ (Go) | Z-score anomaly detection on metrics |
| M23 | Pricing — Multi-factor Dynamic Pricing | ２ (Go) | surge pricing engine |
| M24 | Analytics — AI-generated Dashboards, NL BI Queries | ১ (LLM) | Gemini NL→SQL + explanation |
| M26 | Reviews — AI Review Summaries, Sentiment Analysis | ১ (LLM) | `ai.Summarize()`, `ai.Sentiment()` |
| M37 | Platform AI Brain — Personal Assistant, Business Copilot, Fleet Orchestration, Risk Agents | ১ (LLM) + ２ (Go) | Chat: Gemini, Dispatch: Go, Risk: Go |
| M38 | AI Governance — Drift Detection, Fairness Testing, Human Override, Audit Trail | ２ (Go) + ড্যাশবোর্ড | governance rules, audit logging |
| M39 | Advanced — Voice Commerce | ১ (LLM) | Web Speech API → text → Gemini |

### AI-ছাড়া মডিউল (২৮টি) — কোনো AI দরকার নেই

M06, M07, M08, M09, M11, M16, M17, M20, M21, M25, M27, M28, M29, M30, M31, M32, M33, M34, M35, M36, M40, M41, M42, M43, M44, M45, M46, M47, M48, M49, M50, M51

> **নোট:** M06 (Autonomous Delivery) ভবিষ্যতে IoT/robotics AI দরকার হবে — সেটি Phase 4+ এ।

---

## 13. ফেজ রোলআউট {#13-রোলআউট}

### Phase 1: Core AI (সপ্তাহ ১-২)
- ✅ `ai/provider.go` — AIProvider interface
- ✅ `ai/gemini.go` — GeminiProvider implementation
- ✅ `ai/cache.go` — Redis response caching
- ✅ `ai/ratelimit.go` — Per-user rate limiting
- ✅ Config: `AI_PROVIDER`, `GEMINI_API_KEY` env vars
- ✅ Basic chat endpoint: `POST /ai/chat`

### Phase 2: Customer AI (সপ্তাহ ৩-৪)
- AI Shopping Assistant (chat-widget + function calling) — M14
- NLP Search — M02
- AI Customer Support Chatbot — M18
- Translation (menu, chat) — M01

### Phase 3: Self-Built Algorithms (সপ্তাহ ৫-৬)
- Dispatch Engine — M05
- ETA Prediction — M05
- Surge Pricing — M23
- Fraud Scoring — M19
- Recommendation Engine — M13
- Anomaly Detection — M22

### Phase 4: Advanced AI (সপ্তাহ ৭-৮)
- Merchant AI Copilot — M37
- Admin NL BI Queries — M24
- Review Summary & Sentiment — M26
- Menu Description Generation — M03
- Content Generation (marketing) — M15
- AI Governance Dashboard — M38

### Phase 5: Claude Migration (যখন প্রয়োজন)
- `ai/claude.go` — ClaudeProvider implement
- `.env` change: `AI_PROVIDER=claude`
- A/B test: ১০% traffic Claude, ৯০% Gemini
- Quality comparison → full switch

---

## Go Dependencies (নতুন)

```
go get google.golang.org/genai          # Gemini SDK
# Future:
go get github.com/anthropics/anthropic-sdk-go  # Claude SDK
```

---

> **KAZI SuperApp AI Integration Plan — ৫১ Module AI Coverage**
> ২৩টি AI-ট্যাগড মডিউল | ১০টি LLM ফিচার | ১১টি Self-Built Algorithm | ১১টি Third-Party Service
> Gemini 2.0 Flash Free (১,৫০০ req/day) → Claude API (Future Swap)
