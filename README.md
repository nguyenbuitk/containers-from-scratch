# Phase 0 - Chạy `/bin/bash` trong một process tách riêng (chưa có container gì hết)
Mục tiêu: chỉ chạy một chương trình (bash) bằng Go -> chưa dùng namespace, hostname, choot gì cả.

# Phase 1 - Tách thành 2 phần `run` và `build`
Đây là trick quan trọng nhất của code

Khi run `go run phase1.go run /bin/bash`

`run` sẽ gọi lại chương trình Go này, nhưng với namespace mới

# Phase 2 - Isolation: đổi hostname bằng UTS
Đây là bước đầu tiên có hiệu ứng container-like

Thêm flags namespace:
```bash
cmd.SysProcAttr = &syscall.SysProcAttr {
    Cloneflags: syscall.CLONE_NEWUTS,
}
```
Trong child(): đổi hostname
```bash
syscal.Sethostname([]byte("container"))
```

# Phase 3 - Chạy `ps -ef` nhưng không có PID namespace -> vãn thấy toàn process của host
```bash
```