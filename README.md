# avatargen

Библиотека и CLI-утилита на Go для автоматической генерации PNG-аватаров пользователей.

При каждом запуске программа **запрашивает email интерактивно** — адрес не фиксируется в коде и каждый раз может быть разным.

---

## Возможности

- Случайный цвет фона из JSON-палитры
- Автоматически контрастный цвет текста (белый или чёрный по WCAG)
- Первая буква email по центру, настраиваемый шрифт и размер
- Длинный email обрезается до N символов с многоточием (`US...`)
- Настраиваемые размеры изображения, папка и имя файла
- Возвращает HEX выбранного цвета
- Встроенные ресурсы: работает без внешних файлов «из коробки»
- Валидация конфига на старте — ошибки в параметрах ловятся до генерации
- Рендеринг текста через `golang.org/x/image/font/opentype` (без `freetype`)
- Покрытие тестами **~86%**

---

## Структура проекта

```
avatargen/
├── cmd/
│   └── avatargen/
│       └── main.go          # CLI-утилита
├── pkg/
│   ├── avatar/              # Публичный API библиотеки
│   │   ├── avatar.go
│   │   └── assets/          # Встроенные шрифт и цвета (embed)
│   │       ├── font.ttf
│   │       └── colors.json
│   ├── color/               # Парсинг цветов, контрастность
│   │   ├── color.go
│   │   └── color_test.go
│   ├── config/              # Конфигурация со значениями по умолчанию
│   │   ├── config.go
│   │   └── config_test.go
│   ├── generator/           # Генерация PNG-изображения
│   │   ├── generator.go
│   │   └── generator_test.go
│   └── label/               # Логика формирования подписи из email
│       ├── label.go
│       └── label_test.go
├── assets/                  # Исходные ресурсы
│   ├── font.ttf
│   └── colors.json
├── vendor/                  # Vendored зависимости
├── go.mod
└── README.md
```

---

## Сборка и запуск

### Требования

- Go 1.22+
- Ubuntu / Linux (файлы зависимостей уже в `vendor/`)

### Зависимости

| Модуль | Версия | Назначение |
|---|---|---|
| `golang.org/x/image` | v0.15.0 | `font/opentype` — рендеринг TTF/OTF шрифтов |
| `golang.org/x/text` | v0.14.0 | косвенная зависимость `x/image` |

`github.com/golang/freetype` не используется — заменён на `golang.org/x/image/font/opentype`, который активно поддерживается командой Go.

### Сборка

```bash
go build -mod=vendor -o avatargen ./cmd/avatargen/
```

### Запуск

```bash
./avatargen
```

Программа спросит email:

```
Enter email address: user@example.com
✓ Avatar generated successfully
  File:        ./avatar.png
  Email label: US...
  Color:       #E74C3C (Ализариновый красный)
```

Каждый запуск — новый email, новый случайный цвет.

### Флаги CLI

| Флаг         | По умолчанию | Описание                                      |
|--------------|--------------|-----------------------------------------------|
| `-output`    | `.`          | Папка для сохранения PNG                      |
| `-name`      | `avatar`     | Имя файла без расширения                      |
| `-width`     | `300`        | Ширина изображения в пикселях                 |
| `-height`    | `300`        | Высота изображения в пикселях                 |
| `-size`      | `45`         | Размер шрифта в пунктах                       |
| `-maxchars`  | `2`          | Макс. символов до многоточия                  |
| `-colors`    | _(встроен)_  | Путь к кастомному JSON с цветами              |
| `-font`      | _(встроен)_  | Путь к кастомному `.ttf` шрифту               |

Примеры:

```bash
# Сохранить в папку /var/avatars с именем john
./avatargen -output /var/avatars -name john

# Большой аватар с кастомным шрифтом
./avatargen -width 512 -height 512 -size 80 -font /path/to/myfont.ttf

# Показывать 3 символа перед многоточием
./avatargen -maxchars 3
```

---

## Использование как библиотеки

### Подключение

```go
import "github.com/romankurnosov34/avatargen/pkg/avatar"
import "github.com/romankurnosov34/avatargen/pkg/config"
```

### Быстрый старт (встроенные ресурсы)

```go
gen, err := avatar.NewDefault()
if err != nil {
    log.Fatal(err)
}

result, err := gen.Generate("user@example.com")
if err != nil {
    log.Fatal(err)
}

fmt.Println("Файл:", result.FilePath)
fmt.Println("Цвет:", result.ColorHex)       // например "#E74C3C"
fmt.Println("Название:", result.ColorName)   // например "Ализариновый красный"
```

### С кастомной конфигурацией

```go
cfg := config.Config{
    Width:     512,
    Height:    512,
    FontSize:  80,
    MaxChars:  3,          // "ROM..." для roman@example.com
    OutputDir: "/var/avatars",
    FileName:  "myavatar", // сохранится как /var/avatars/myavatar.png
    // ColorsPath: "/path/to/colors.json",  // опционально
    // FontPath:   "/path/to/font.ttf",     // опционально
}

gen, err := avatar.New(cfg)
if err != nil {
    log.Fatal(err)
}

result, err := gen.Generate("roman@example.com")
```

### Аватар по ID пользователя

```go
// Файл автоматически называется user_42.png
result, err := gen.GenerateForUser(42, "roman@example.com")
```

Метод не изменяет конфигурацию генератора — безопасно вызывать несколько раз.

### Структура Result

```go
type Result struct {
    FilePath  string  // полный путь к PNG
    ColorHex  string  // "#E74C3C"
    ColorName string  // "Ализариновый красный"
}
```

---

## Конфигурация

Все параметры хранятся в `config.Config`. Нулевые значения заменяются дефолтными автоматически через `config.New(cfg)`.

| Поле         | Тип       | Умолч.     | Описание                                        |
|--------------|-----------|------------|-------------------------------------------------|
| `Width`      | `int`     | `300`      | Ширина PNG в пикселях                           |
| `Height`     | `int`     | `300`      | Высота PNG в пикселях                           |
| `FontSize`   | `float64` | `45`       | Размер шрифта в пунктах                         |
| `MaxChars`   | `int`     | `2`        | Символов до `...` (`"US..."` для длинных email) |
| `OutputDir`  | `string`  | `"."`      | Папка для сохранения                            |
| `FileName`   | `string`  | `"avatar"` | Имя файла без `.png`                            |
| `ColorsPath` | `string`  | `""`       | JSON с цветами; `""` → встроенный               |
| `FontPath`   | `string`  | `""`       | TTF-шрифт; `""` → встроенный                   |
| `RNG`        | `*rand.Rand` | `nil`   | Свой генератор случайных чисел (для тестов)     |

### Валидация

`generator.New` / `avatar.New` вызывают `config.Validate` до применения дефолтов.
Если переданы некорректные значения (отрицательная ширина/высота, размер шрифта вне диапазона, отрицательный `MaxChars`), генератор вернёт ошибку сразу при создании — без попытки сгенерировать изображение.

Нулевые значения (`0`, `""`) валидны — они означают «использовать значение по умолчанию».

```go
_, err := avatar.New(config.Config{Width: -100})
// err: "invalid config: config validation failed:\n  - Width must not be negative"
```

---

## Формат JSON цветов

```json
[
  {
    "name": "Ализариновый красный",
    "hex": "#E74C3C",
    "r": "231",
    "g": "76",
    "b": "60"
  }
]
```

Можно передать любой файл такой структуры через `-colors` или `config.ColorsPath`.

---

## Логика формирования подписи

| Email               | MaxChars | Результат |
|---------------------|----------|-----------|
| `user@example.com`  | 2        | `US...`   |
| `roman@mail.ru`     | 2        | `RO...`   |
| `ab@x.com`          | 2        | `AB...`   |
| `a@b.c`             | 2        | `A`       |
| `hello@world.com`   | 3        | `HEL...`  |

На **изображении** всегда рисуется только **первая буква** email.  
Полный лейбл (с многоточием) используется в выводе CLI и может применяться в UI.

---

## Тесты

```bash
# Запустить все тесты
go test -mod=vendor ./pkg/...

# С покрытием
go test -mod=vendor ./pkg/... -cover

# Подробный вывод
go test -mod=vendor ./pkg/... -v
```

Текущее покрытие: **~86%** (требование ТЗ: ≥30%).

---

## Детали реализации

**Контрастность текста** определяется по формуле относительной яркости WCAG:
- Тёмный фон → белый текст
- Светлый фон → чёрный текст

**Рендеринг шрифта**: используется `golang.org/x/image/font/opentype` + `font.Drawer` вместо устаревшего `github.com/golang/freetype`. Поддерживаются TTF и OTF.

**Thread safety**: `Generator` не является потокобезопасным. Для конкурентного использования создавайте отдельный экземпляр на каждую горутину.

**Встроенные ресурсы** (`go:embed`) позволяют использовать библиотеку без внешних файлов. При указании `ColorsPath` или `FontPath` файл загружается с диска вместо встроенного.
