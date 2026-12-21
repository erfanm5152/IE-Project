# Messenger Coursework

A group Web Programming project at Amirkabir University of Technology. The repository contains a React messaging interface and a Go implementation of the messaging REST API.

![Service layout with the React client using Firebase and Socket.IO, and the Go REST API using PostgreSQL](docs/service-layout.png)

## Problem and solution

Let users register, maintain contacts, find conversations and exchange messages through an inbox. The React coursework client presents these actions using views for sign-in, profiles, the feed and direct messages. Its Firebase-backed data path and live Socket.IO events drive those views. The Go coursework service implements the data and request side with HTTP handlers and a PostgreSQL repository. Its route table below gives the request sequence for testing the REST version separately from the archived React service configuration.

## React client

![Home screen from a local build of the archived React client](docs/react-landing-page.png)

The React project in [frontend/](frontend/) contains the landing and authentication screens, profiles, an inbox and direct messages. The archived client uses Firebase Authentication and Firestore for account and chat data, and a separate Socket.IO endpoint for live events. Copy [frontend/.env.example](frontend/.env.example) to frontend/.env.local and fill in your own Firebase Web app settings. Socket.IO and Algolia search are optional and use the supplied client settings when configured. Use a search-only Algolia key on the client.

The archived package lock uses React Scripts 4 and Node Sass 6. Use a compatible local Node.js runtime such as Node 16 and install with the legacy peer-dependency settings used by the project. [Node Sass compatibility table](https://github.com/sass/node-sass#node-version-support-policy)

```powershell
cd frontend
npm ci --legacy-peer-deps
npm start
```

## Go and PostgreSQL

The Go service uses Echo for HTTP routing and GORM for persistence. Create a local PostgreSQL database, set `MESSENGER_DATABASE_DSN` to its connection string, set `MESSENGER_JWT_SECRET` to a local random signing secret of at least 32 bytes, then start the API from the repository root.

```powershell
$env:MESSENGER_DATABASE_DSN = 'host=127.0.0.1 port=5432 user=messenger password=local-demo dbname=messenger sslmode=disable'
$env:MESSENGER_JWT_SECRET = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
go run .
```

The Go API listens on `127.0.0.1:8080`. Start with account registration and login, then use the returned user ID for the contacts and chats endpoints. Use a REST client to send requests to this implementation.

| Operation | Example route |
| --- | --- |
| Register and sign in | `POST /api/register`, `POST /api/login` |
| List contacts | `GET /api/users/:id/contacts` |
| List a user's chats | `GET /api/users/:id/chats` |
| Add a message | `POST /api/users/:id/chats/:chat_id/messages` |

Routes are registered in [the Go handler](internal/infra/http/handler/user.go).

### Walk through a conversation

Register two local demo accounts and sign in as one of them. Registration returns a numeric account ID with HTTP 201. Login returns HTTP 202 with the account and an authorization token. For the authenticated steps, set the `Authorization` header to the token value returned by the login handler.

| Step | Request | What to inspect in a successful response |
| --- | --- | --- |
| Find the second account | `GET /api/users?keyword=<query>` | Matching users and the second account's ID |
| Save an address-book entry | `POST /api/users/:id/contacts` with `contact_id` and `contact_name` | The saved contact and its display name |
| Open a conversation | `POST /api/users/:id/chats` with `user` set to the second account's ID | The chat object and its ID |
| Send a message | `POST /api/users/:id/chats/:chat_id/messages` with `message` set to `"Hello from my local demo."` | The stored message and its sender and receiver IDs |
| Read the conversation | `GET /api/users/:id/chats/:chat_id` | The chat and its messages |

Here `:id` is the signed-in user's ID. The request shapes are defined in the [Go request models](internal/infra/http/request/user.go). For the separate React interface, start with the [client component guide](frontend/README.md).
