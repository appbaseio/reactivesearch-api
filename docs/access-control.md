# Access control

Every request to ReactiveSearch API needs a credential. There are two kinds:

- A **user** is a person or service with a login. The admin user is created on first start from the `USERNAME` and `PASSWORD` environment variables.
- A **permission** is an API key. A user creates it and gives it a limited set of rights, for example to use in a web app.

Both are sent as Basic Auth. The endpoints are in the [REST API reference](https://api.reactivesearch.io/).

## Users

- `username`: uniquely identifies the user
- `password`: verifies the identity of the user. It's stored as a bcrypt hash
- `is_admin`: whether the user is an admin
- `categories`: the [categories](#categories) of APIs the user can call
- `acls`: narrows access within Elasticsearch [categories](#acls)
- `ops`: the [operations](#operations) the user can perform
- `indices`: names or patterns of the indices the user can access
- `email`: the user's email address
- `created_at`: when the user was created

## Permissions (API keys)

Create one with `POST /_permission`. The response holds a generated `username` and `password`, which together are the key.

- `username`, `password`: generated for you
- `owner`, `creator`: the users that own and created the permission
- `description`: what the key is for
- `categories`: the [categories](#categories) of APIs the key can call
- `acls`: narrows access within Elasticsearch [categories](#acls)
- `ops`: the [operations](#operations) the key can perform
- `indices`: names or patterns of the indices the key can access
- `limits`: requests per second for each category, such as `reactivesearch_limit`, and `ip_limit`, the requests per hour for each client IP address
- `sources`: client IP ranges the key accepts, in CIDR notation
- `referers`: referers the key accepts
- `include_fields`, `exclude_fields`: fields to return or leave out by default
- `reactivesearchConfig`: limits for the query API
  - `maxSize`: the largest `size` a query can ask for
  - `maxAggregationSize`: the largest `aggregationSize` a query can ask for
  - `disableQueryDSL`: when `true`, `defaultQuery` and `customQuery` can only refer to a stored query, not hold raw Query DSL
- `role`: links the key to a role in a [JWT](#jwt)
- `ttl`: how long the key works after it's created, in nanoseconds. `-1` means it doesn't expire
- `created_at`: when the key was created

**Set `categories`, `ops` and `indices` yourself.** If an admin leaves them out, the key gets read, write and delete access to every index and nearly every category.

### Keys in a web or mobile app

Anyone who uses your app can read a key that ships with it. Give that key only what every visitor may do: the `reactivesearch` category, the `read` operation and the indices your app searches. Setting `disableQueryDSL` and `maxSize` limits what a query can ask for. The [quick start](../README.md#3-create-a-key-for-your-app) has an example.

## Categories

Categories control which APIs a credential can call. Some match a group of Elasticsearch APIs: `docs`, `search`, `indices`, `cat`, `clusters` and `misc`.

The others cover ReactiveSearch API's own endpoints: `reactivesearch` (the query API), `analytics`, `rules`, `searchrelevancy`, `synonyms`, `suggestions`, `storedquery`, `pipelines`, `cache`, `ai`, `logs`, `uibuilder`, `searchgrader`, `sync`, `user`, `permission`, `auth` and `streams`.

See [categories](categories.md) for the Elasticsearch APIs behind each one.

## ACLs

ACLs narrow access further within an Elasticsearch category. Each ACL matches an action of the Elasticsearch API, such as `bulk` or `msearch`. If you don't set any, a credential gets all the ACLs of its categories. See the [list of ACLs](acls.md).

## Operations

- `read`: read requests
- `write`: write requests
- `delete`: delete requests

A credential needs each operation it uses. For example, `["read", "write"]` allows reads and writes but no deletes. See [operations](op.md).

## JWT

You can also sign in with a JSON Web Token signed with an RSA key (RS256, RS384 or RS512), sent as a bearer token.

1. Set the public key, either with `PUT /_public_key` or by pointing the `JWT_RSA_PUBLIC_KEY_LOC` environment variable to a file on the server.
2. Create a permission with a `role`.
3. Put that role in the token's `role` claim. To read it from another claim, set `role_key` when you set the public key.

With the `minimal` and `standard` [setup profiles](env-vars.md), set the key with the environment variable.
