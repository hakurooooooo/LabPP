# Лабораторная работа 10. Криптография и защита соединений

Все команды выполняются в PowerShell из папки `lab10PP`. Для списка команд выполните `go run .`. Утилита читает по одной строке на каждый запрос. Имена команд и примеры ввода используют ASCII.

## 1. Хэши и проверка целостности

```powershell
"abc" | go run . hash
"abc" | go run . hash md5
"abc" | go run . hash sha512
go run . check sha256
```

Алгоритм по умолчанию — SHA-256. Для последней команды введите `abc`, затем его хэш `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad`. Результат — `Hash matches.`. Повторите со строкой `abcd` и тем же хэшем, чтобы увидеть `hash mismatch`. MD5 включён для учебного сравнения.

## 2. AES

```powershell
go run . encrypt
go run . decrypt
```

При шифровании введите демонстрационный ключ `0123456789abcdef` и строку `Hello Bob`. Скопируйте выведенный Base64. При расшифровании введите тот же ключ и скопированную строку. Результат — `Hello Bob`. Ключ должен занимать 16, 24 или 32 байта. AES-GCM при каждом шифровании создаёт новый случайный nonce и сохраняет его вместе с шифротекстом и тегом в Base64. При неверном ключе или изменении данных расшифрование завершается ошибкой.

## 3. Передача подписанного сообщения

В рабочей папке уже созданы `keys/` и `certs/`. В чистой копии проекта подготовьте их один раз командами `go run . keygen` и `go run . certgen`. Генераторы сохраняют существующие файлы и сообщают, если каталог уже существует.

```powershell
"Meet at 10" | go run . sign
go run . verify
```

Алиса подписывает текст закрытым ключом Ed25519 из `keys/private.pem`. Первая команда записывает сообщение и подпись в `message.json`, заменяя предыдущее сообщение. Боб получает этот файл и проверяет его второй командой с заранее полученным открытым ключом Алисы `keys/public.pem`. Для демонстрации на двух компьютерах скопируйте Бобу программу, этот открытый ключ по тому же пути и файл сообщения. Измените текст в JSON и повторите проверку — программа выведет `invalid signature`.

Для отдельного примера асимметричного шифрования есть пара RSA-2048. Команда `go run . rsa-encrypt` читает короткую строку (до 190 байт) и шифрует открытым ключом `keys/encrypt.pem`. Команда `go run . rsa-decrypt` принимает полученный Base64 и использует закрытый ключ `keys/decrypt.pem`. Используется RSA-OAEP с SHA-256.

## 4. TCP через взаимный TLS

В первом терминале запустите сервер, во втором — клиент.

```powershell
go run . tcp-server
```

```powershell
"Hello server" | go run . tcp-client
```

Ответ — `Received: Hello server`. Как и в лабораторной № 7, сервер принимает строки, подтверждает получение и обслуживает соединения в отдельных горутинах. Клиент проверяет цепочку сертификатов и имя сервера до отправки строки. Сервер требует сертификат клиента, выданный учебным центром сертификации. Используется TLS 1.3. Адрес по умолчанию — `127.0.0.1:8444`, переменная настройки — `TCP_ADDR`. Сертификат сервера выпущен для localhost и петлевых IP-адресов.

## 5–6. REST API, роли, сессии и CSRF

API продолжает работу с таблицей пользователей SQLite из предыдущей лабораторной. По умолчанию база создаётся в `users.db`, адрес HTTPS — `127.0.0.1:8443`. Учётные записи для входа — `admin` и `user`. Задайте им разные пароли в терминале сервера.

```powershell
$env:LAB10_ADMIN_PASSWORD = "demo-admin-10"
$env:LAB10_USER_PASSWORD = "demo-user-10"
go run . api
```

| Маршрут | Доступ |
| --- | --- |
| POST /login | Вход по логину и паролю, тело JSON |
| GET /users, GET /users/{id} | user и admin |
| POST /users, PUT /users/{id}, DELETE /users/{id} | admin |
| POST /logout | user и admin, отзыв текущей сессии |

После входа сервер создаёт сессию на один час, возвращает случайный Bearer-токен и отдельный CSRF-токен, а также устанавливает сессионную cookie с атрибутами Secure, HttpOnly и SameSite=Strict. Сессии хранятся в памяти сервера. Для запросов с cookie, меняющих данные, нужен заголовок `X-CSRF-Token`. Для клиента, который явно отправляет Bearer-токен, достаточно заголовка `Authorization`. Права определяются ролью в серверной сессии.

**Пример для второго терминала PowerShell.** curl проверяет HTTPS-сертификат по локальному файлу центра сертификации.

```powershell
$url = "https://127.0.0.1:8443"
$ca = "certs/ca.pem"
$admin = '{"login":"admin","password":"demo-admin-10"}' | curl.exe -sS --cacert $ca -H "Content-Type: application/json" --data-binary "@-" "$url/login" | ConvertFrom-Json
curl.exe -i --cacert $ca -H "Authorization: Bearer $($admin.token)" "$url/users"
curl.exe -i --cacert $ca -H "Authorization: Bearer invalid" "$url/users"
```

Первый GET вернёт 200, второй — 401. Теперь выполните два запроса с сессионной cookie. Первый получит 403, второй создаст пользователя и вернёт 201.

```powershell
$cookie = "__Host-lab10=$($admin.token)"
$body = '{"name":"Alice","age":21,"email":"alice@example.com"}'
$body | curl.exe -i --cacert $ca -b $cookie -H "Content-Type: application/json" --data-binary "@-" "$url/users"
$body | curl.exe -i --cacert $ca -b $cookie -H "Content-Type: application/json" -H "X-CSRF-Token: $($admin.csrf)" --data-binary "@-" "$url/users"
```

Для проверки ролей войдите как `user` и попробуйте добавить запись. Даже с действующим токеном сервер вернёт 403. Затем завершите сессию администратора и проверьте отзыв токена.

```powershell
$userSession = '{"login":"user","password":"demo-user-10"}' | curl.exe -sS --cacert $ca -H "Content-Type: application/json" --data-binary "@-" "$url/login" | ConvertFrom-Json
$body | curl.exe -i --cacert $ca -H "Authorization: Bearer $($userSession.token)" -H "Content-Type: application/json" --data-binary "@-" "$url/users"
curl.exe -i --cacert $ca -X POST -H "Authorization: Bearer $($admin.token)" "$url/logout"
curl.exe -i --cacert $ca -H "Authorization: Bearer $($admin.token)" "$url/users"
```

Ожидаемые статусы последних двух команд — 204 и 401.

## Автотесты

```powershell
go test -v ./...
```

Тесты используют временные ключи, сертификаты, порты и базы данных. Проверяются хэш-функции, AES, RSA, подписи, подключение по mTLS, отказы для недоверенных сертификатов и неверного имени сервера, CRUD, роли, отзыв сессии и CSRF.
