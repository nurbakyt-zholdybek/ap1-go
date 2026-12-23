## Summary endpoint

Command:
```
curl.exe -i "localhost:8080/books/summary?after=1990"
```

Output:
```
HTTP/1.1 200 OK
Content-Type: application/json
...
{"after":1990,"count":455,"total":1000}
```
## How it works
When a request comes to /books/summary, the Go server starts a goroutine for it. ServeMux routes it to the summary function. This function reads the after value from the query string and passes it to batch.CountChannels. When the client disconnects, the request context is cancelled, so the workers stop running.

## Unknown route

Command:
```
curl.exe -i localhost:8080/authors
```

Output:
```
HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
...
404 page not found
```