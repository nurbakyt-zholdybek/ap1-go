# Week 2: Book Catalog

The catalog uses a **slice** to keep the books in the order they were added,
so we can list them in order and show the first N books.
It also uses a **map** from book ID to the position in the slice,
so we can find a book or check a duplicate ID in one step instead of checking every book.
The map stores only the position, not a copy of the book, so there is only one copy
of each book and the data can never disagree with itself.

Run: `go run .` (catalog demo) and `go run ./exercises` (exercises B1–B4, I1–I4).