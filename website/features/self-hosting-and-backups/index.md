# Self-hosting and SQLite backups

Run PocketPress as a Go binary or with Docker. Choose your database, persist your uploads and make restorable backups of your SQLite blog.

```
./pocketpress serve
```

## Choose where the blog runs

Use the server installer on Debian or Ubuntu, run the Go binary directly or deploy with Docker. The admin and content API run on your infrastructure, and your frontend can live on a different host.

## Keep the data across deployments

Choose SQLite, PostgreSQL or MySQL for the installation. For SQLite in Docker, mount a persistent volume for the database and local uploads. Reuse the same volume and application secrets when upgrading.

## Plan for a restore

For SQLite, schedule backups and download a snapshot to store outside the server. Keep the keys needed for the installation and follow the restore procedure when recovering the blog. For an external database, use your database provider’s backup process.

[Read the hosting and backup guide](https://pocketpress.312.sh/docs/guides/README.md#backups) · [Media library](https://pocketpress.312.sh/features/media-library/index.md)
