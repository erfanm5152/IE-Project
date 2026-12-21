# React messenger client

The archived React client has its own Firebase-backed workflow. See the [repository overview](../README.md#react-client) for local setup, compatible dependencies and a landing-page capture.

| View | What it does | Source |
| --- | --- | --- |
| Landing page | Introduces the interface and links into sign-up or sign-in | [Home view](src/Home/Home.jsx) |
| Sign-in and registration | Handles the user account forms for the Firebase-backed path | [Sign-in](src/components/auth/SignIn.jsx) · [Sign-up](src/components/auth/SignUp.jsx) |
| Profile | Presents a user's profile in the application shell | [Profile view](src/components/Profile/Profile.jsx) |
| Direct messages | Shows a conversation in the messenger shell | [Direct message view](src/components/DM/DM.jsx) |

Copy .env.example to .env.local and add client configuration for your own Firebase app. Keep service credentials on the server. Use local test accounts to explore account and conversation screens. [Client environment example](.env.example) · [Go REST implementation walkthrough](../README.md#walk-through-a-conversation)
