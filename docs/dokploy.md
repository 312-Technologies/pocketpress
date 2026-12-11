# Install PocketPress on Dokploy

This installs the blog backend and admin on your server. It builds the tagged PocketPress release from GitHub and stores SQLite, local uploads and SQLite backups in a named Docker volume.

1. In your Dokploy project, create a **Docker Compose** service. Choose **Raw** as the source and paste the [Compose file](examples/dokploy.compose.yaml).
2. In **Environment**, set `PP_PUBLIC_URL` to the public HTTPS address of the admin, such as `https://press.example.com`. Set `PP_APP_SECRET`, `PP_ENCRYPTION_KEY` and `PP_SETUP_TOKEN` to three separate values. Run `openssl rand -hex 32` once for each value. Save them for subsequent deployments.
3. Point the domain's DNS record at your Dokploy server. Under **Domains**, add that hostname, select service **pocketpress**, set the container port to **8090** and path to **/**, and enable HTTPS with Let's Encrypt.
4. Click **Deploy**. After the build completes, open `/healthz` on your domain and check for `"status":"ok"`. Open `/setup`, select **SQLite** and **local storage**, enter the setup code from `PP_SETUP_TOKEN` and create the owner account.

For updates, take a backup, update the release tag and matching `VERSION` in the Compose file, and redeploy the same service with its existing volume and keys. Run one PocketPress instance per SQLite volume. Keep a backup outside the volume for server recovery.

[Dokploy Compose documentation](https://docs.dokploy.com/docs/core/docker-compose) · [Domain routing](https://docs.dokploy.com/docs/core/docker-compose/domains)
