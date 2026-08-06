# Web Scraper

Web scraper viết bằng **Go**, dùng `chromedp` (headless Chrome) để crawl website và convert nội dung sang Markdown.

## Yêu cầu

- Go 1.26+
- Google Chrome / Chromium (chromedp cần nó để chạy headless)

## Cấu trúc

```
cmd/scraper/main.go     CLI (Cobra): 2 lệnh `fetch` và `crawl`
internal/crawler/       Dùng chromedp lấy HTML thật (có scroll để lazy-load)
internal/parser/        Lọc nội dung theo selector (include/exclude)
internal/converter/     HTML → Markdown
internal/storage/       Lưu .md theo domain vào output/
internal/config/        Cấu hình (config.yaml hoặc mặc định)
```

## Cách chạy

**1. Build:**

```bash
go mod tidy
go build -o scraper ./cmd/scraper
```

**2. Tạo `config.yaml` (tùy chọn)** ở root:

```yaml
output_dir: "./output"
headless: true
timeout: 30s
rate_limit: 1s
user_agent: "Mozilla/5.0 ..."
selectors:
  include: ["main", ".content", "article", "section", "body"]
  exclude: ["nav", "footer", ".sidebar", "script", "style", "iframe", "header", "aside"]
```

> Không có file thì chạy config mặc định (`output_dir: ./output`).

**3. Chạy scraper:**

```bash
# Fetch 1 trang
./scraper fetch https://example.com

# Fetch từ file (lưu ý: hiện tại code đọc cả file thành 1 chuỗi, nên chỉ nhận file 1 dòng)
./scraper fetch -i urls.txt

# Crawl toàn bộ site theo depth
./scraper crawl https://example.com --depth 2
```

Kết quả lưu dạng `output/<domain>/<path>.md` kèm frontmatter.

## Ghi chú

- Lệnh `fetch -i` hiện chỉ đọc cả file thành một chuỗi URL, nên dùng khi file chỉ chứa 1 URL.
- Cần cài Google Chrome/Chromium trước khi chạy.
