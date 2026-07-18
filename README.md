# Bitrix Copy Changes

Локальная CLI-утилита для Bitrix-проектов. Она копирует файлы из директорий разработки модуля, например `local/modules/*/install/components`, в директории, откуда Bitrix реально выполняет код, например `bitrix/components`.

Основной сценарий: разработчик меняет файлы в `from`, запускает `sync` или держит запущенным `watch`, и изменения автоматически попадают в `to`.

## Установка

В репозитории есть готовые бинарники:

| ОС | Архитектура | Файл |
| --- | --- | --- |
| Linux | amd64 | `dist/bitrix-copy-linux-amd64` |
| Windows | amd64 | `dist/bitrix-copy-windows-amd64.exe` |
| macOS | Intel | `dist/bitrix-copy-darwin-amd64` |
| macOS | Apple Silicon | `dist/bitrix-copy-darwin-arm64` |

Linux:

```bash
./dist/bitrix-copy-linux-amd64 sync
./dist/bitrix-copy-linux-amd64 watch
```

Windows:

```powershell
.\dist\bitrix-copy-windows-amd64.exe sync
.\dist\bitrix-copy-windows-amd64.exe watch
```

macOS:

```bash
./dist/bitrix-copy-darwin-arm64 sync
./dist/bitrix-copy-darwin-arm64 watch
```

Пока проект находится в разработке, команды можно запускать через Go:

```bash
go run . sync
go run . watch
```

Для сборки бинарника:

```bash
go build -o bitrix-copy .
```

После этого:

```bash
./bitrix-copy sync
./bitrix-copy watch
```

## Конфиг

Конфиг называется `.bitrix-copy.yaml`. Если флаг `--config` не передан, приложение ищет этот файл в текущей директории.

Пример:

```yaml
mappings:
  - from: local/modules/*/install/components
    to: bitrix/components

  - from: local/modules/*/install/admin
    to: bitrix/admin

ignore:
  - ".git/**"
  - ".idea/**"
  - "*.tmp"
  - "*.swp"

debounceMs: 200
```

Пути `from` и `to` считаются относительно директории, где лежит `.bitrix-copy.yaml`. Эта директория считается project root.

## Команды

Ручная синхронизация:

```bash
go run . sync
```

С явным путем к конфигу:

```bash
go run . sync --config /path/to/project/.bitrix-copy.yaml
```

Watch-режим:

```bash
go run . watch
```

Подробный вывод:

```bash
go run . sync --verbose
go run . watch --verbose
```

Без `--verbose` выводится краткая сводка. С `--verbose` выводятся операции по отдельным файлам.

## Mappings

`from` всегда указывает на директорию. Копируются только файлы внутри `from`, пустые директории не создаются.

Для mapping:

```yaml
from: local/modules/*/install/components
to: bitrix/components
```

файл:

```text
local/modules/vendor.demo/install/components/mcart/demo/class.php
```

будет скопирован в:

```text
bitrix/components/mcart/demo/class.php
```

Относительный путь считается от конкретной source-директории `install/components`.

## Wildcard

`from` поддерживает один wildcard `*`.

Правила MVP:

- `*` означает ровно один сегмент пути.
- В одном `from` допускается не больше одного `*`.
- `to` не поддерживает wildcard.
- Если wildcard `from` не нашел директорий, команда выводит warning.

Пример:

```yaml
from: local/modules/*/install/admin
to: bitrix/admin
```

может раскрыться в:

```text
local/modules/vendor.demo/install/admin -> bitrix/admin
local/modules/acme.shop/install/admin -> bitrix/admin
```

## Ignore

Ignore-правила применяются к пути файла относительно конкретной source-директории.

Поддерживаются правила:

```yaml
ignore:
  - ".git/**"
  - ".idea/**"
  - "*.tmp"
  - "*.swp"
```

Например, для source-директории:

```text
local/modules/vendor.demo/install/components
```

файл:

```text
local/modules/vendor.demo/install/components/mcart/demo/debug.tmp
```

проверяется как:

```text
mcart/demo/debug.tmp
```

и будет пропущен по правилу `*.tmp`.

## Watch

`watch` рекурсивно подписывается на все директории внутри resolved `from`.

Он копирует файл при:

- создании;
- изменении;
- переименовании, если файл существует по новому пути.

Если внутри source создается новая директория, watcher добавляет подписку на нее.

`debounceMs` задает паузу перед копированием файла после серии событий. Значение по умолчанию: `200`.

## Ограничения MVP

- Удаление файлов не синхронизируется.
- Изменения внутри `to` не отслеживаются.
- Target-файл всегда перезаписывается.
- `from` должен быть директорией.
- Пути, выходящие за project root через `../`, запрещены.
- Symlink-директории не обходятся.
- Symlink-файлы пропускаются.
- Atomic copy через временный файл и rename пока не используется.
