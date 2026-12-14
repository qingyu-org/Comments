# Docker

Qingyu Comments provides Docker images for the backend program to accelerate the deployment process and offer a good deployment experience.

Images are published to GitHub Container Registry as `ghcr.io/qingyu-org/comments`, and their versions are kept in sync with the [Releases](https://github.com/qingyu-org/Comments/releases).

## Pulling the Image

```bash
docker pull ghcr.io/qingyu-org/comments:latest
```

## Mainland China Mirror

If `ghcr.io` is slow, try the mirror:

```bash
docker pull ghcr.jnu.edu.cn/qingyu-org/comments:latest
```

## Creating the Container

::: tip

It is recommended to use Docker Compose. Refer to the steps on the [Program Deployment](../deploy) page.

:::

## Generating the Configuration File

```bash
docker run -it -v $(pwd)/data:/data --rm ghcr.io/qingyu-org/comments:latest gen config data/artalk.yml
```

## Restart

After modifying the configuration file, you need to restart to apply the changes.

```bash
# Docker Compose
docker-compose restart

# Docker
docker restart artalk
```

## Stop

```bash
# Docker Compose
docker-compose stop

# Docker
docker stop artalk
```

## Upgrade

Delete the existing container, pull the latest image, and then recreate the container.

### Docker Compose

```bash
docker-compose down
docker-compose pull
docker-compose up -d
```

### Docker

```bash
docker stop artalk
docker rm artalk
docker pull ghcr.io/qingyu-org/comments:latest
```

::: tip
For breaking changes, refer to the release notes: [Releases](https://github.com/qingyu-org/Comments/releases)
:::

## Historical Versions

Images are automatically built and released with the repository tags. You can pull images of different versions.

```bash
docker pull ghcr.io/qingyu-org/comments:<version>
```

## Entering the Container

```bash
# Docker Compose
docker-compose exec artalk bash

# Docker
docker exec -it artalk bash
```

## Multi-Platform Compatibility

Docker images are provided for linux/amd64 and linux/arm64. For more platforms, download the binary build and deploy it using the [Binary Deployment](../deploy.md#binary) method.
