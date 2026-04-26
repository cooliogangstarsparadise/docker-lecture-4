# Практическая работа: публикация Docker-образа в registry

Этот проект подготовлен как небольшой практический пример для лекции по работе с Docker Registry. Его задача показать полный базовый цикл публикации контейнерного образа:

1. собрать приложение;
2. упаковать его в Docker-образ;
3. назначить образу тег с адресом registry;
4. выполнить `push`;
5. убедиться, что образ появился в registry;
6. запустить контейнер уже из registry.

В качестве демонстрационного приложения используется небольшой HTTP-сервис на Go. В качестве registry используется локальный реестр, поднятый через Docker Compose.

## Цель практики

После выполнения этой работы студент должен понимать:

- чем отличается локальный Docker-образ от образа, опубликованного в registry;
- зачем используется команда `docker tag`;
- как выполняется `docker push`;
- как проверить наличие образа в registry;
- как запускать контейнер не из локальной сборки, а из опубликованного образа.

## Состав проекта

В репозитории находятся следующие файлы:

- [main.go](/Users/alex/Desktop/Projects/docker-lecture-4/main.go) — HTTP-сервис на Go;
- [Dockerfile](/Users/alex/Desktop/Projects/docker-lecture-4/Dockerfile) — инструкция сборки контейнерного образа;
- [compose.yaml](/Users/alex/Desktop/Projects/docker-lecture-4/compose.yaml) — локальный registry и сервис для запуска образа из registry;
- [Makefile](/Users/alex/Desktop/Projects/docker-lecture-4/Makefile) — готовые команды для демонстрации;
- [go.mod](/Users/alex/Desktop/Projects/docker-lecture-4/go.mod) — описание Go-модуля.

## Что делает сервис

После запуска приложение доступно по адресу `http://localhost:8080`.

Поддерживаются следующие маршруты:

- `GET /healthz` — проверка, что сервис запущен;
- `GET /api/info` — информация о сервисе, версии, времени сборки и hostname контейнера;
- `GET /api/slug?text=Hello Docker` — пример простой прикладной логики.

Этот сервис выбран специально как минимальный и понятный: он достаточно простой, чтобы не отвлекать от темы лекции, и при этом даёт полезные HTTP-эндпоинты для проверки результата после запуска контейнера.

## Предварительные требования

Перед началом работы желательно убедиться, что в системе установлены:

- Docker и Docker Compose;
- Go 1.24+;
- `curl` для проверки HTTP-запросов.

В этом проекте локальный registry публикуется на `localhost:5001`. Порт `5000` не используется, потому что на некоторых системах macOS он уже может быть занят системными процессами.

## Архитектура демонстрации

Сценарий практики выглядит так:

1. локально собирается Docker-образ `registry-demo:1.0.0`;
2. тому же образу назначается второе имя `localhost:5001/registry-demo:1.0.0`;
3. этот образ отправляется в локальный registry;
4. затем контейнер запускается уже по имени из registry.

Важно: `docker tag` не создаёт новый образ "с нуля". Эта команда просто назначает существующему образу дополнительное имя.

## Быстрый сценарий демонстрации

Ниже приведён основной сценарий, который удобно показывать на лекции последовательно, шаг за шагом.

### Шаг 1. Поднять локальный registry

```bash
docker compose up -d registry
```

Проверка:

```bash
curl http://localhost:5001/v2/_catalog
```

Ожидаемый смысл результата: registry доступен и пока ещё не содержит образов.

### Шаг 2. Собрать Docker-образ приложения

```bash
docker build \
  --build-arg VERSION=1.0.0 \
  --build-arg BUILD_TIME="$(date -u +"%Y-%m-%dT%H:%M:%SZ")" \
  -t registry-demo:1.0.0 .
```

Что делает эта команда:

- `docker build` запускает сборку образа;
- `--build-arg VERSION=1.0.0` передаёт в `Dockerfile` версию приложения;
- `--build-arg BUILD_TIME=...` передаёт время сборки;
- `-t registry-demo:1.0.0` задаёт локальное имя и тег образа;
- `.` означает, что контекстом сборки является текущая директория.

После этого в локальном Docker-хранилище появляется образ `registry-demo:1.0.0`.

### Шаг 3. Назначить тег для registry

```bash
docker tag registry-demo:1.0.0 localhost:5001/registry-demo:1.0.0
```

Смысл этого шага:

- исходное локальное имя: `registry-demo:1.0.0`;
- имя для публикации в registry: `localhost:5001/registry-demo:1.0.0`.

Именно наличие адреса registry в имени образа позволяет Docker понять, куда отправлять образ при выполнении `push`.

### Шаг 4. Отправить образ в registry

```bash
docker push localhost:5001/registry-demo:1.0.0
```

На этом этапе Docker загружает слои образа в локальный registry.

### Шаг 5. Проверить, что образ опубликован

```bash
curl http://localhost:5001/v2/_catalog
curl http://localhost:5001/v2/registry-demo/tags/list
```

Первая команда показывает список репозиториев в registry, вторая — список тегов для `registry-demo`.

### Шаг 6. Запустить контейнер из опубликованного образа

```bash
docker run --rm -p 8080:8080 localhost:5001/registry-demo:1.0.0
```

Проверка:

```bash
curl http://localhost:8080/healthz
curl "http://localhost:8080/api/slug?text=Push%20to%20Registry"
curl http://localhost:8080/api/info
```

## Вариант запуска через Docker Compose

После публикации образа можно показать и второй сценарий: запуск сервиса через `compose`, где образ берётся из registry.

Запуск:

```bash
docker compose up -d app-from-registry
```

Проверка:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/api/info
```

Остановка:

```bash
docker compose rm -sf app-from-registry
```

Этот вариант полезен для объяснения, что `docker compose` не только собирает контейнеры локально, но и может использовать опубликованные образы из registry.

## Команды через Makefile

Для ускорения демонстрации основные действия вынесены в [Makefile](/Users/alex/Desktop/Projects/docker-lecture-4/Makefile).

Основные команды:

```bash
make registry-up
make registry-down
make docker-build
make docker-tag
make docker-push
make catalog
make tags
make app-up
make app-down
```

Краткий смысл команд:

- `make registry-up` — поднять локальный registry;
- `make registry-down` — остановить и удалить контейнеры Compose;
- `make docker-build` — собрать Docker-образ приложения;
- `make docker-tag` — назначить тег с адресом registry;
- `make docker-push` — отправить образ в registry;
- `make catalog` — посмотреть список репозиториев в registry;
- `make tags` — посмотреть теги опубликованного образа;
- `make app-up` — запустить приложение из registry через Compose;
- `make app-down` — остановить сервис приложения.

## Полезные пояснения для лекции

### Что такое тег образа

Тег — это человекочитаемое имя образа в формате:

```text
<repository>:<tag>
```

Например:

- `registry-demo:1.0.0`
- `localhost:5001/registry-demo:1.0.0`

Во втором случае к имени добавлен адрес registry, поэтому образ можно отправить туда командой `docker push`.

### Почему используется локальный registry

Локальный registry удобен для обучения, потому что:

- не требует внешней инфраструктуры;
- не требует учётных записей и авторизации;
- позволяет сосредоточиться именно на механике `tag` и `push`.

После освоения этого сценария тот же подход переносится на GitLab Container Registry, GitHub Container Registry, Harbor, Nexus и другие реестры.

### Чем локальный registry отличается от GitLab Registry

С технической точки зрения процесс почти одинаков:

- образ собирается локально;
- образ получает тег с адресом удалённого registry;
- выполняется `docker login`, если требуется авторизация;
- выполняется `docker push`.

Например, вместо:

```bash
localhost:5001/registry-demo:1.0.0
```

может использоваться:

```bash
registry.gitlab.com/<namespace>/<project>/registry-demo:1.0.0
```
