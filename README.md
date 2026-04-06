# Kindle Server (Kindle 传书)

一个轻量级的 Go 语言 Web 服务，用于将本地的电子书文件（`.azw3`, `.mobi` 等）展示在网页上，方便 Kindle 等设备通过内置浏览器进行下载。

## ✨ 特性

- **极简设计**：专为 Kindle 内置浏览器优化的极简下载页面和登录页面。
- **安全鉴权**：提供基于 JWT 的账号密码登录，防止网站内容被非法扫描和非法下载。
- **防止爆破**：支持单 IP 每日错误登录次数限制（默认 10 次）。
- **动态扫描**：后台定时自动扫描配置的电子书目录，即放即看。
- **日志管理**：内置基于 `lumberjack` 的日志管理，支持日志自动按天、按大小（最大 10MB）轮转压缩。
- **灵活配置**：使用 `.env` 环境配置文件，支持自定义监听端口、扫描目录、扫描间隔等。
- **便捷部署**：提供 `Makefile` 和 `start.sh`，支持一键交叉编译并作为后台守护进程在 Linux 上运行。

## 🚀 快速开始

### 1. 下载源码并编译

请确保你已经安装了 [Go 环境](https://go.dev/doc/install)。

```bash
# 下载代码后进入项目目录
cd kindle-server

# 编译适用于 Linux amd64 和 arm64 的二进制文件
make build
```

编译完成后，会在当前目录生成 `kindle-server-linux-amd64` 和 `kindle-server-linux-arm64` 两个可执行文件。

### 2. 启动服务

你可以直接运行二进制文件，或者使用提供的 `start.sh` 脚本在后台作为守护进程启动。

**直接运行 (本地测试):**
```bash
go run .
```

**使用脚本运行 (Linux 部署推荐):**
```bash
# 启动服务 (默认启动 amd64 版本)
./start.sh start

# 停止服务
./start.sh stop

# 查看服务状态
./start.sh status

# 重启服务
./start.sh restart

# 注意：如果你的 Linux 是 arm64 架构（如树莓派），请指定 ARCH 变量
ARCH=arm64 ./start.sh start
```

### 3. 配置文件 (`.env`)

首次启动程序时，如果当前目录（二进制文件所在目录）下没有 `.env` 文件，程序会自动生成一个包含默认配置的 `.env` 文件。

生成的默认配置如下，你可以根据自己的需求进行修改并**重启服务**：

```dotenv
# 服务监听端口，默认 8080
PORT=8080

# 登录鉴权用户名
USERNAME=admin

# 登录鉴权密码
PASSWORD=admin

# 单 IP 每天允许最大错误登录次数
MAX_LOGIN_TRIES=10

# JWT 密钥，请修改为随机字符串
JWT_SECRET=default-secret-change-me

# 本地扫描文件目录 (存放电子书的文件夹名)
DOCS_DIR=docs

# 扫描间隔（秒），默认 3 秒
SCAN_INTERVAL=3

# 日志输出目录
LOG_DIR=logs
```

### 4. 使用方法

1. 将你的 `.azw3` 或 `.mobi` 格式的电子书文件放入 `docs` 目录（或者你 `.env` 中配置的 `DOCS_DIR` 目录）中。
2. 确保 Kindle 设备和服务器在同一局域网，或者你的服务器有公网 IP。
3. 在 Kindle 的“体验版网页浏览器”中输入服务器的地址（例如 `http://192.168.1.100:8080`）。
4. 输入 `.env` 中配置的账号密码进行登录。
5. 登录成功后，点击书名即可开始下载到 Kindle 本地。

## 🛠 开发与构建

**清理构建文件:**
```bash
make clean
```
