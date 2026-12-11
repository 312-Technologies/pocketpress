# Installation tokens

[Open the token generator](https://pocketpress.312.sh/install/)

Generate three private values for a new PocketPress installation on any host.

Choose **Generate tokens**. Save PP_SETUP_TOKEN, PP_APP_SECRET and PP_ENCRYPTION_KEY with **Copy all as .env** or **Download .txt**.

Save these values in your host’s environment settings before starting PocketPress. Enter the matching setup code at `/setup`. Keep the same keys across upgrades.

Paste into a new Compose service under Advanced → Import, point the domain at Dokploy, and deploy.
