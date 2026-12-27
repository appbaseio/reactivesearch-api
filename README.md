# ReactiveSearch API

[![Tests](https://github.com/appbaseio/reactivesearch-api/actions/workflows/tests.yml/badge.svg)](https://github.com/appbaseio/reactivesearch-api/actions/workflows/tests.yml) [![Docker](https://github.com/appbaseio/reactivesearch-api/actions/workflows/docker-image.yml/badge.svg)](https://github.com/appbaseio/reactivesearch-api/actions/workflows/docker-image.yml) [![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

**The search backend you'd otherwise build in front of Elasticsearch or OpenSearch.**

Your web and mobile apps query ReactiveSearch API with limited API keys, and your cluster's credentials stay on the server. You also get what a search box needs beyond the engine itself: a simple query API, suggestions, relevance rules, analytics and AI answers.

It's free, open source and self-hosted. There's no paid tier. Your documents and search analytics are stored in your own cluster.

```mermaid
flowchart LR
    A["Web, mobile and<br/>server apps"] -- "limited API key" --> B["ReactiveSearch API"]
    D["Dashboard"] -- "admin login" --> B
    B -- "cluster credentials" --> C[("Your Elasticsearch<br/>or OpenSearch")]
    B -. "optional" .-> E["AI provider"]
```

[Quick start](#quick-start) · [Is it a good fit?](#is-it-a-good-fit) · [Deploy](#deploy) · [Documentation](#documentation)

## What it saves you from building

Elasticsearch and OpenSearch are search engines, not backends for an app. Putting one behind a search box usually means writing and running a service in between. This is that service.

| Without it, you'd write | With ReactiveSearch API |
| --- | --- |
| A proxy that keeps cluster credentials out of the browser | API keys limited by index, operation, result size, request rate and expiry |
| Query DSL for every search box, facet, filter and range | Short JSON queries that you link together, so picking a facet updates the results |
| Search-as-you-type | Suggestions from your index, popular and recent searches, FAQs and entries you feature |
| A code change each time a result should rank higher | Query rules, relevance settings and synonyms that you change through the API or dashboard |
| Event tracking for search | Popular searches, searches with no results, clicks, conversions and latency |
| Glue code for embeddings and external APIs | Pipelines made of built-in stages and your own JavaScript |

## Is it a good fit?

**It suits you if:**

- You run Elasticsearch or OpenSearch, or plan to, and users will search it from a website or app.
- You want search on your own infrastructure.
- You'd rather configure a search backend than maintain one.

**You may not need it if:**

- Only your own server queries the cluster, and you're happy writing Query DSL.
- You don't want to run a cluster at all. ReactiveSearch API needs one, managed or your own.
- You mainly search logs or metrics. This is built for search inside products and sites.

## Quick start

You need [Docker](https://docs.docker.com/get-started/get-docker/) with Compose. This starts ReactiveSearch API with a single-node Elasticsearch, for trying things out locally.

### 1. Start the services

```sh
git clone https://github.com/appbaseio/reactivesearch-api-docker.git
cd reactivesearch-api-docker
```

The template sets its own version of the API image. To run the latest release, change the tag of `appbaseio/reactivesearch-api` in `docker-compose-with-elasticsearch.yaml` to `9.5.0`. Then start it:

```sh
docker compose -f docker-compose-with-elasticsearch.yaml up -d
```

For OpenSearch, use `docker-compose-with-opensearch.yaml` in both places.

Once the containers are up, this returns your cluster's name and version:

```sh
curl http://localhost:8000 -u rs-admin-user:rs-password
```

### 2. Add some data

Elasticsearch's document APIs work through ReactiveSearch API, so you can index documents the way you already do.

```sh
curl -X POST "http://localhost:8000/books/_bulk?refresh=true" \
  -u rs-admin-user:rs-password \
  -H "Content-Type: application/x-ndjson" \
  --data-binary @- <<'NDJSON'
{"index":{"_id":"1"}}
{"title":"Dune","author":"Frank Herbert","genre":"Science fiction"}
{"index":{"_id":"2"}}
{"title":"Dune Messiah","author":"Frank Herbert","genre":"Science fiction"}
{"index":{"_id":"3"}}
{"title":"Emma","author":"Jane Austen","genre":"Romance"}
NDJSON
```

### 3. Create a key for your app

This key can only search the `books` index. It can't ask for more than 50 results per query or send raw Query DSL.

```sh
curl -X POST http://localhost:8000/_permission \
  -u rs-admin-user:rs-password \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Book search in the web app",
    "categories": ["reactivesearch"],
    "ops": ["read"],
    "indices": ["books"],
    "reactivesearchConfig": { "maxSize": 50, "disableQueryDSL": true }
  }'
```

The response holds a generated `username` and `password`. Together they are the key. Anyone who opens your site can read a key that's used in the browser, so give it only what every visitor may do.

### 4. Search with it

```sh
curl -X POST http://localhost:8000/books/_reactivesearch \
  -u "<username>:<password>" \
  -H "Content-Type: application/json" \
  -d '{
    "query": [
      {
        "id": "results",
        "type": "search",
        "dataField": ["title", "author"],
        "value": "dune",
        "size": 10
      },
      {
        "id": "genres",
        "type": "term",
        "dataField": ["genre.keyword"],
        "react": { "and": "results" }
      }
    ]
  }'
```

One request returns the matching books under `results` and the genre counts for those books under `genres`. The `react` property links them, so you don't write the aggregation or repeat the search.

### 5. Open the dashboard

Sign in at [dash.reactivesearch.io](https://dash.reactivesearch.io/) with the URL `http://localhost:8000` and the username and password from step 1. You can browse indices, create keys, tune relevance, write pipelines and read analytics there.

![ReactiveSearch dashboard showing the cluster overview](assets/reactivesearch-dashboard-overview.png)

**Next steps:** [query API reference](https://docs.reactivesearch.io/docs/search/reactivesearch-api/reference) · [pipeline guides](https://docs.reactivesearch.io/docs/pipelines/how-to/) · [build a search UI](https://www.reactivesearch.io/how-to/build-search-ui)

## What's included

Everything below is in the open-source build. Some features need the `standard` or `full` [setup profile](#setup-profiles).

### Access control

Create users and API keys, and limit each one to certain indices, operations and API categories. Keys can also have a rate limit per category, a maximum result size and an expiry. See [access control](docs/access-control.md).

### Query API

Describe each search box, facet, range or map filter as a small JSON query, and link them with `react`. The API turns them into Elasticsearch or OpenSearch queries and runs them in one request. [ReactiveSearch](https://github.com/appbaseio/reactivesearch) (React, Vue) and [Searchbox](https://github.com/appbaseio/searchbox) (React, Vue, React Native, Flutter, JavaScript) are UI libraries that send these queries for you.

### Relevance

- **Query rules** promote or hide results, rewrite search terms, add filters or run a script. They can depend on the query, filters, index or a time window, and scripts can also run on a schedule. A server can hold up to 100 rules.
- **Relevance settings** store field weights, typo tolerance and result settings for each index.
- **Synonyms** are managed for each index.

### Pipelines

Replace the fixed request flow with your own steps. Built-in stages cover queries, caching, analytics, vector search, embeddings, AI answers and HTTP requests. Others query MongoDB or Solr. You can write stages in JavaScript with `async`/`await` and `fetch`, run stages in parallel, run them only when a condition holds, and keep versions of a pipeline. The [`pipelines`](pipelines) folder has examples.

### Vector search and AI answers

- **Vector search** runs kNN queries on Elasticsearch and OpenSearch, with vectors you supply or embeddings from OpenAI.
- **AI answers** send the top search results to a language model and return an answer based on them. Follow-up questions and streaming are supported.
- **Models:** AI answers use your own OpenAI or Azure OpenAI key. The default model is `gpt-6-luna`, and you can enter any model name. Models from other providers can work through a gateway that accepts Azure OpenAI requests. Embeddings use OpenAI's `text-embedding-3-small`, `text-embedding-3-large` or `text-embedding-ada-002`.

### Analytics, logs and caching

- **Analytics** cover popular searches, searches with no results, clicks, conversions, filters and latency. Send `"recordAnalytics": true` in a request's `settings` to record it.
- **Request logs** can be searched through the API and dashboard. The Docker Compose template includes the Fluent Bit service that stores them in your cluster.
- **Caching** keeps repeated searches in memory, or in Redis if you configure it. It's off until you turn it on.

## Deploy

### Run it next to a cluster you have

```sh
docker run -d -p 8000:8000 \
  -e ES_CLUSTER_URL="https://user:password@your-cluster.example.com:9200" \
  -e USERNAME="choose-a-username" \
  -e PASSWORD="choose-a-strong-password" \
  appbaseio/reactivesearch-api:9.5.0
```

- **Always set `USERNAME` and `PASSWORD`.** They create the admin account. Without them the server creates one with a default login.
- **Cluster access:** ReactiveSearch API creates and manages its own indices, so the cluster account needs the rights to do that.
- **HTTPS:** put a reverse proxy in front, as the [Docker Compose template](https://github.com/appbaseio/reactivesearch-api-docker) does with Nginx, or use the [`--https` flag](docs/development.md#https).
- **Elasticsearch Serverless:** leave the credentials out of `ES_CLUSTER_URL` and set `ES_API_KEY`. Serverless is detected on startup.

### Setup profiles

ReactiveSearch API keeps its settings and analytics in indices on your cluster. Set `RS_SETUP_PROFILE` to choose how many it creates, which matters on small or shard-limited clusters.

| Profile | Primary shards | What you get |
| --- | --- | --- |
| `minimal` | 4 | Users, API keys and pipelines |
| `standard` | 12 | `minimal`, plus analytics, request logs, relevance settings and synonyms |
| `full` (default) | About 35 to 48 | `standard`, plus query rules, popular, featured and FAQ suggestions, caching, AI answers in the query API and stored queries |

The AI and embedding stages in pipelines take their own key, so they don't need `full`. See [environment variables](docs/env-vars.md) for the details.

### Try it on free hosting

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/appbaseio/reactivesearch-api)

You can pair a free web service on Render with [Aiven's free OpenSearch](https://aiven.io/free-opensearch) for a prototype.

1. Create the OpenSearch service on Aiven and copy its service URI, which includes the credentials.
2. Click **Deploy to Render**. Set `ES_CLUSTER_URL` to that URI, and choose a `USERNAME` and `PASSWORD`.
3. Check that it's up:

```sh
curl https://<your-service>.onrender.com -u "<username>:<password>"
```

The Render setup uses the `minimal` profile, so analytics, query rules and the other features above are off. Aiven's free plan allows 20 shards, which leaves room for `standard` but not `full`. Render's free services also stop after 15 minutes without traffic and take about a minute to start again.

## Documentation

**In this repository**

- [Access control](docs/access-control.md): users, API keys, [categories](docs/categories.md), [ACLs](docs/acls.md) and [operations](docs/op.md)
- [Environment variables](docs/env-vars.md): cluster access, Serverless and setup profiles
- [Development](docs/development.md): building from source, flags, logging, profiling, HTTPS and tests
- [Plugins](docs/plugins.md): how the server is put together and how to extend it

**On the web**

- [Query API reference](https://docs.reactivesearch.io/docs/search/reactivesearch-api/reference)
- [REST API reference](https://api.reactivesearch.io/)
- [Pipelines](https://docs.reactivesearch.io/docs/pipelines/concepts/) and [query rules](https://docs.reactivesearch.io/docs/search/rules/)
- [Installation guide](https://docs.reactivesearch.io/docs/gettingstarted/install/)

## Contributing

Bug reports and pull requests are welcome. To build and test your change, start with the [development guide](docs/development.md). See the [releases](https://github.com/appbaseio/reactivesearch-api/releases) for what has changed.

## License

[Apache License 2.0](LICENSE)
