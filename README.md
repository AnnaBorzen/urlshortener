## Практическое задание: Разработка тестируемого приложения

### Быстрый старт

```
# Скачайте Go модули
go mod download
```

```
# Запуск на http://localhost:8085/
go run ./
```

## 📌 API Endpoints

|Метод	| Endpoint | Описание                   |
|-------------|---------|----------------------------|
|GET	|/{short_url}	| Перейти по короткому URL      |
|POST	|/shorten	| Создать новый короткий URL |

## Запуск тестов 

#### Вывести все результаты
`go test -v`

#### Проверка создания нового short_url
`go test -run TestURLShortener_Shorten -v`

#### Тест получения оригинального URL
`go test -run TestURLShortener_GetOriginal -v`

#### Проверка ответа сервера при создании нового short_url
`go test -run TestShorteningURL -v`

#### Проверка ответа сервера при получении оригинального URL
`go test -run TestGetOriginalURL -v`

## Покрытие 
![img.png](img_test/img.png)
![img_1.png](img_test/img_1.png)
