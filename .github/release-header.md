## Docker images

Docker images for this release and all future releases are published to GitHub Container Registry (GHCR):

- `ghcr.io/qingyu-org/comments:{{VERSION}}`
- `ghcr.io/qingyu-org/comments:latest`

> **Image package renamed:** container images now use `ghcr.io/qingyu-org/comments` (previously `ghcr.io/qingyu-org/commits`). The old `commits` package is no longer updated.

If `ghcr.io` is slow or unavailable in mainland China, try the `ghcr.jnu.edu.cn` mirror:

```bash
docker pull ghcr.jnu.edu.cn/qingyu-org/comments:latest
```

## Docker 镜像

本版本及后续版本的 Docker 镜像均发布在 GitHub Container Registry（GHCR）：

- `ghcr.io/qingyu-org/comments:{{VERSION}}`
- `ghcr.io/qingyu-org/comments:latest`

> **镜像包更名：** 容器镜像现已改用 `ghcr.io/qingyu-org/comments`（原为 `ghcr.io/qingyu-org/commits`），旧的 `commits` 包已停止更新。

国内访问 `ghcr.io` 不畅时，可以尝试 `ghcr.jnu.edu.cn` 镜像站：

```bash
docker pull ghcr.jnu.edu.cn/qingyu-org/comments:latest
```
