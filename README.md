# adsvkcom

Read-only Go-клиент для [VK Ads API](https://ads.vk.com).

Read-only Go client for the [VK Ads API](https://ads.vk.com).

## Возможности / Features

**RU**

- Read-only доступ к `ads.vk.com` (только GET-запросы)
- Типизированные модели данных
- Автопагинация: `ListAllAdPlans`, `ListAllAdGroups`, `ListAllBanners`, `ListAllLeads`, `CollectAll`
- Обработка ошибок API через `APIError`
- Настройка HTTP-клиента и базового URL: `WithHTTPClient`, `WithBaseURL`

**EN**

- Read-only access to `ads.vk.com` (GET requests only)
- Typed data models
- Auto-pagination: `ListAllAdPlans`, `ListAllAdGroups`, `ListAllBanners`, `ListAllLeads`, `CollectAll`
- API error handling via `APIError`
- Configurable HTTP client and base URL: `WithHTTPClient`, `WithBaseURL`

## Установка / Installation

```bash
go get github.com/Constantine-Ka/adsvkcom
```

## Быстрый старт / Quick start

**RU**

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Constantine-Ka/adsvkcom"
)

func main() {
	c := adsvkcom.NewClient(os.Getenv("VK_ADS_TOKEN"))

	plans, err := c.ListAdPlans(context.Background(), adsvkcom.ListAdPlansParams{
		ListParams: adsvkcom.ListParams{Limit: 50},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("count:", plans.Count)
}
```

Пример запроса статистики:

```go
stats, err := c.GetStatisticsV3(context.Background(), adsvkcom.StatObjectAdPlans, adsvkcom.StatisticsV3Request{
	StatisticsRequest: adsvkcom.StatisticsRequest{
		DateFrom: "2025-01-01",
		DateTo:   "2025-01-31",
	},
	Limit: 100,
})
```

**EN**

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Constantine-Ka/adsvkcom"
)

func main() {
	c := adsvkcom.NewClient(os.Getenv("VK_ADS_TOKEN"))

	plans, err := c.ListAdPlans(context.Background(), adsvkcom.ListAdPlansParams{
		ListParams: adsvkcom.ListParams{Limit: 50},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("count:", plans.Count)
}
```

Statistics example:

```go
stats, err := c.GetStatisticsV3(context.Background(), adsvkcom.StatObjectAdPlans, adsvkcom.StatisticsV3Request{
	StatisticsRequest: adsvkcom.StatisticsRequest{
		DateFrom: "2025-01-01",
		DateTo:   "2025-01-31",
	},
	Limit: 100,
})
```

## Аутентификация / Authentication

**RU**

Библиотека **не реализует** OAuth2, client credentials, refresh token и другие flow авторизации VK Ads. Это сделано намеренно: access token получается **вне** SDK через сервис [vitamin.tool](https://vitamin.tool).

Клиент ожидает уже готовый Bearer-токен при создании:

```go
c := adsvkcom.NewClient(accessToken)
```

Токен можно передать через переменную окружения (например, `VK_ADS_TOKEN`) или секрет-хранилище. Ответственность за генерацию, ротацию и актуальность токена лежит на vitamin.tool, а не на этой библиотеке.

**EN**

The library **does not implement** OAuth2, client credentials, refresh tokens, or other VK Ads authorization flows. This is intentional: the access token is obtained **outside** the SDK via the [vitamin.tool](https://vitamin.tool) service.

The client expects a ready-made Bearer token at creation time:

```go
c := adsvkcom.NewClient(accessToken)
```

Pass the token via an environment variable (e.g. `VK_ADS_TOKEN`) or a secret store. Token generation, rotation, and freshness are handled by vitamin.tool, not by this library.

```mermaid
flowchart LR
    vitaminTool[vitamin.tool] -->|"generates access token"| app[Your application]
    app -->|"NewClient(token)"| adsvkcom[adsvkcom client]
    adsvkcom -->|"Bearer token"| vkAds[ads.vk.com API]
```

## Поддерживаемые методы / Supported methods

**RU**

**Кампании (ad plans)**

- `ListAdPlans`, `GetAdPlan`, `ListAllAdPlans`

**Группы объявлений (ad groups)**

- `ListAdGroups`, `GetAdGroup`, `ListAllAdGroups`

**Баннеры**

- `ListBanners`, `GetBanner`, `ListAllBanners`, `ResolveURL`

**Справочники и аккаунт**

- `ListRegions`, `GetTargetingsTree`, `ListSegments`, `ListPackages`, `GetUser`, `ListAgencyClients`

**Лиды (lead ads)**

- `ListLeadForms`, `ListLeads`, `ListAllLeads`

**Статистика**

- `GetStatisticsV2`, `GetStatisticsV3`, `GetAdPlanStatisticsV3`, `GetAdGroupStatistics`, `GetGoalsStatistics`, `GetInAppStatistics`, `GetFastStat`

**EN**

**Ad plans**

- `ListAdPlans`, `GetAdPlan`, `ListAllAdPlans`

**Ad groups**

- `ListAdGroups`, `GetAdGroup`, `ListAllAdGroups`

**Banners**

- `ListBanners`, `GetBanner`, `ListAllBanners`, `ResolveURL`

**Reference data and account**

- `ListRegions`, `GetTargetingsTree`, `ListSegments`, `ListPackages`, `GetUser`, `ListAgencyClients`

**Lead ads**

- `ListLeadForms`, `ListLeads`, `ListAllLeads`

**Statistics**

- `GetStatisticsV2`, `GetStatisticsV3`, `GetAdPlanStatisticsV3`, `GetAdGroupStatistics`, `GetGoalsStatistics`, `GetInAppStatistics`, `GetFastStat`

## Пагинация / Pagination

**RU**

Одностраничные методы возвращают `ListResponse[T]` с полями `Count`, `Offset`, `Limit` и `Items`. Методы `ListAll*` и функция `CollectAll` автоматически обходят страницы, увеличивая `offset`, пока не будут получены все записи.

**EN**

Single-page methods return `ListResponse[T]` with `Count`, `Offset`, `Limit`, and `Items`. The `ListAll*` methods and `CollectAll` helper automatically iterate through pages by incrementing `offset` until all records are fetched.

## Обработка ошибок / Error handling

**RU**

Ошибки API возвращаются как `*adsvkcom.APIError` с полями `StatusCode`, `Code`, `Message` и `Fields`.

**EN**

API errors are returned as `*adsvkcom.APIError` with `StatusCode`, `Code`, `Message`, and `Fields`.

```go
plans, err := c.ListAdPlans(ctx, params)
if err != nil {
	var apiErr *adsvkcom.APIError
	if errors.As(err, &apiErr) {
		fmt.Printf("API error %s: %s\n", apiErr.Code, apiErr.Message)
		return
	}
	panic(err)
}
```

## Разработка / Development

```bash
go test ./...
```

## Ограничения / Limitations

**RU**

- Только чтение (GET); создание, изменение и удаление объектов не поддерживаются
- Встроенная авторизация отсутствует — access token получается через [vitamin.tool](https://vitamin.tools)
- Официальная документация API: [VK Ads API](https://ads.vk.com/en/help/features/help_api)

**EN**

- Read-only (GET); create, update, and delete operations are not supported
- No built-in authorization — the access token is obtained via [vitamin.tool](https://vitamin.tools)
- Official API documentation: [VK Ads API](https://ads.vk.com/en/help/features/help_api)
