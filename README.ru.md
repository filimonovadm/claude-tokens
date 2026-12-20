# claude-tokens

Небольшое приложение для строки меню macOS: показывает, сколько израсходовано из лимитов Claude, чтобы не упереться в них посреди задачи.

[English version](README.md)

На иконке два прогресс-бара, цвет меняется от зелёного к красному:

- **верхний** — текущая сессия (окно 5 часов);
- **нижний** — недельный лимит (окно 7 дней).

По клику видны точные проценты и время до сброса.

> [!NOTE]
> Неофициальный инструмент, никак не связан с Anthropic. Использует тот же эндпоинт, что и веб-версия
> claude.ai. Он недокументирован и может измениться в любой момент.

## Установка

Нужны macOS (Apple Silicon или Intel), а для сборки — Go (версия в `go.mod`) и Xcode Command Line Tools.

- **Готовый бинарь** — в [Releases](https://github.com/filimonovadm/claude-tokens/releases).
- **Из исходников:**

```bash
git clone https://github.com/filimonovadm/claude-tokens.git
cd claude-tokens
make install     # сборка, копия в ~/.local/bin, автозапуск через launchd
```

`make uninstall` удаляет бинарь и LaunchAgent. Просто запустить: `make build && ./claude-tokens`.

## Авторизация

**Через Claude Desktop (по умолчанию).** Если Claude Desktop установлен и вы в нём авторизованы, настраивать ничего не нужно. При первом запуске macOS спросит, можно ли `security` получить доступ к **Claude Safe Storage** — нажмите **Always Allow**. После повторного входа в Claude Desktop новая сессия подхватится сама.

**Вручную.** В конфиге укажите одно из полей:

| Поле           | Что это                                                                 |
|----------------|-------------------------------------------------------------------------|
| `cookies_file` | Файл с заголовком `Cookie` из DevTools → Network на claude.ai. Относительный путь — от папки конфига. Перечитывается при каждом обновлении. |
| `session_key`  | Значение куки `sessionKey` (можно добавить `session_key_lc`).            |
| `cookies`      | Заголовок `Cookie` прямо в JSON.                                         |

## Настройка

Конфиг не обязателен. Берётся первый найденный файл:

1. `~/Library/Application Support/claude-tokens/config.json`
2. `config.json` рядом с бинарём

```json
{
  "refresh_interval": 60
}
```

`refresh_interval` — в секундах (по умолчанию 60, минимум 10). Логи пишутся в stderr, а при запуске через LaunchAgent — в `/tmp/claude-tokens.log`.

## Как это работает и безопасность

Пароль из Keychain → ключ AES (PBKDF2) → расшифровка куки `sessionKey` из снимка SQLite-базы Claude Desktop → запросы к `claude.ai/api/organizations/{id}/usage`. Подробная схема и описание пакетов — в [английском README](README.md#how-it-works).

- Кука отправляется только на `https://claude.ai`, другой сетевой активности и телеметрии нет.
- Временная копия базы кук создаётся с правами `0600` в приватной temp-папке и сразу удаляется.
- User-Agent честный: `claude-tokens/<версия>`.
- Сессионная кука даёт полный доступ к аккаунту — не коммитьте `config.json` и `cookies.txt`.

## Лицензия

[MIT](LICENSE)
