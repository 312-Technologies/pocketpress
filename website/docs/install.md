# Install PocketPress

[Open the token generator](https://pocketpress.312.sh/install/)

Create keys for a new deployment in this browser. Save them before reloading or closing the tab.

Choose **Generate tokens**. Save PP_SETUP_TOKEN, PP_APP_SECRET and PP_ENCRYPTION_KEY with **Copy all as .env** or **Download .txt**.

Save these values in your host’s environment settings before starting PocketPress. Enter the matching setup code at `/setup`. Keep the same keys across upgrades.

Paste into a new Compose service under Advanced → Import, point the domain at Dokploy, and deploy.

## Choose your host

Docker Compose

On a server with Git, Docker and the Compose plugin, download the release.

```
git clone --branch v0.1.0-beta.11 --depth 1 https://github.com/312-Technologies/pocketpress.git
cd pocketpress
```

[Generate tokens](https://pocketpress.312.sh/install/#token-generator) and select **Copy all as .env**. Paste the values into a private `.env` file beside `docker-compose.yml`. Add your public address and start the service.

```
# .env — replace with your domain
PP_PUBLIC_URL=https://press.example.com
```

```
docker compose up -d --build
```

Point your domain at the server. Configure your HTTPS reverse proxy to forward requests to `127.0.0.1:8090`. Compose keeps SQLite and uploads in the `pocketpress_data` volume.

Dokploy

1. [Generate tokens](https://pocketpress.312.sh/install/#token-generator) and save your setup code. Expand **Import into Dokploy**, enter your domain and copy the configuration.
2. Create a Compose service and paste the configuration under **Advanced → Import**.
3. Point your domain at the Dokploy server. Check that the domain uses HTTPS and routes to `pocketpress` on port `8090`, then deploy.

Already deployed from the catalog? Use the existing `PP_SETUP_TOKEN` from your service’s environment.

Debian or Ubuntu

On a fresh server, point your domain at its IP address and allow inbound traffic on ports 80 and 443. The installer needs ports 80, 443 and 8090 available. Replace the example domain before running these commands.

```
curl -fsSLo pocketpress-install.sh https://github.com/312-Technologies/pocketpress/releases/download/v0.1.0-beta.11/install.sh
sudo sh pocketpress-install.sh press.example.com
```

The installer configures HTTPS, generates the keys and prints your setup URL and code. Use that code in the wizard.

## Finish setup

1. Visit `/healthz` on your domain and check for `"status":"ok"`.
2. Open `/setup` on the same domain. Enter the setup code from your deployment and create the owner account.
3. Choose SQLite and local uploads for a single-server blog, or connect your PostgreSQL or MySQL database. Sign in and publish your first post.

Before upgrading, back up your data and save a copy off the server. Reuse your volume and keys when you redeploy.

[Connect your frontend →](https://pocketpress.312.sh/docs/)
