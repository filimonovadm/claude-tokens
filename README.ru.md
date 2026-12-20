# claude-tokens

[![CI](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml/badge.svg)](https://github.com/filimonovadm/claude-tokens/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Лимиты Claude всегда на виду, в строке меню macOS.

[English version](README.md)

<p align="center">
  <img src="docs/screenshot.png" width="220" alt="Меню claude-tokens: сессия 3%, недельный лимит 91%, сброс в понедельник в 19:00">
</p>

## Зачем

У Claude два лимита, на 5 часов и на неделю, и замечаешь их обычно тогда, когда Claude перестаёт отвечать посреди задачи. В Claude Desktop расход виден в меню трея, но сама иконка ничего не показывает, с первого клика там часто старые цифры, а время до сброса округлено до часов.

Здесь индикатор и есть иконка: две полоски, сверху сессия, снизу неделя, и обе краснеют по мере расхода. По клику видны точные проценты, время до сброса с минутами, а для недели ещё день и час сброса.

Пример на скриншоте: сессия на 3%, а неделя уже на 91%, и до сброса полтора дня. Такое лучше знать заранее, пока остаток не ушёл на мелочь.

Если вы вошли в Claude Desktop, настраивать ничего не нужно, а после повторного входа ничего не надо перезапускать. Телеметрии нет. Это один бинарник на 10 МБ, который ходит только на claude.ai.

> [!NOTE]
> Это неофициальный инструмент, к Anthropic он отношения не имеет. Данные берутся из того же
> эндпоинта, что использует веб-версия claude.ai. Эндпоинт не документирован и может измениться
> или пропасть в любой момент.

## Установка

Нужна macOS на Apple Silicon или Intel. Для сборки из исходников ещё понадобятся Go (версия указана в `go.mod`) и Xcode Command Line Tools.

### Готовый бинарник

Универсальный бинарник можно скачать со страницы [Releases](https://github.com/filimonovadm/claude-tokens/releases) или из терминала:

```bash
curl -fsSLO https://github.com/filimonovadm/claude-tokens/releases/latest/download/claude-tokens-darwin-universal.tar.gz
tar -xzf claude-tokens-darwin-universal.tar.gz
./claude-tokens
```

### Из исходников

```bash
git clone https://github.com/filimonovadm/claude-tokens.git
cd claude-tokens
make install     # сборка, копия в ~/.local/bin, автозапуск через launchd
```

После пересборки `make restart` перезапустит агент. `make uninstall` удалит бинарник и LaunchAgent. Попробовать без установки можно так: `make build && ./claude-tokens`.

## Авторизация

### Через Claude Desktop (по умолчанию)

Если [Claude Desktop](https://claude.ai/download) установлен и вы в нём авторизованы, больше ничего не нужно. При первом запуске macOS спросит, можно ли программе `security` получить доступ к «Claude Safe Storage». Нажмите **Always Allow**, иначе вопрос будет всплывать каждый раз, когда приложению понадобится заново прочитать сессию.

### Вручную

Если Claude Desktop нет, укажите куку в конфиге одним из полей:

| Поле           | Что это                                                                 |
|----------------|-------------------------------------------------------------------------|
| `cookies_file` | Файл с заголовком `Cookie` из DevTools → Network на claude.ai. Относительный путь считается от папки конфига. Файл перечитывается при каждом обновлении. |
| `session_key`  | Значение куки `sessionKey`, можно вместе с `session_key_lc`.             |
| `cookies`      | Заголовок `Cookie` прямо в JSON.                                         |

## Настройка

Конфиг не обязателен. Используется первый найденный файл:

1. `~/Library/Application Support/claude-tokens/config.json`
2. `config.json` рядом с бинарником

```json
{
  "refresh_interval": 60
}
```

`refresh_interval` задаётся в секундах: по умолчанию 60, минимум 10. Логи идут в stderr, а под launchd в `/tmp/claude-tokens.log`.

## Как это устроено

Claude Desktop написан на Electron, поэтому хранит куки так же, как Chromium: в SQLite-базе, зашифрованными ключом, который выводится из пароля в Keychain. Начиная с 24-й версии схемы перед каждым значением ещё лежит SHA-256 от домена. Приложение этот хэш проверяет, и если ключ не тот или кука чужая, вы получите понятную ошибку, а не мусор.

Дальше всё просто. Расшифрованный `sessionKey` идёт в `claude.ai/api/organizations`, чтобы узнать ID организации, а потом в `/api/organizations/{id}/usage` за цифрами. Схема и описание пакетов есть в [английском README](README.md#how-it-works).

## Безопасность

Кука уходит только на `https://claude.ai`. Читаются ровно две куки для `claude.ai`, `sessionKey` и `sessionKeyLC`. Базу кук приложение копирует во временную папку с правами `0600`, читает и сразу удаляет, больше на диск ничего не пишется. В запросах оно честно представляется как `claude-tokens/<версия>` и не притворяется браузером.

Помните, что сессионная кука даёт полный доступ к аккаунту Claude. Не коммитьте `config.json` и `cookies.txt`, оба уже в `.gitignore`.

## Разработка

```bash
make test        # go test -race ./...
make lint        # golangci-lint
make universal   # бинарник arm64 + x86_64 в dist/
```

CI на каждый пуш прогоняет vet, тесты с race-детектором, линтер и собирает универсальный бинарник. Тег `v*` публикует релиз на GitHub с архивом и контрольными суммами.

## Лицензия

[MIT](LICENSE)
