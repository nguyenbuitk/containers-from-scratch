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
go run main.go run ps -ef
```
Code tương tự phase 2 vẫn chạy được, vì child() chỉ exec command, và hiện không isolate PID

# Phase 4 - Thêm PID namespace (mỗi container có PID #1 riêng)
Add flag:
```bash
Clonelags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID,
```

Nhưng để `ps -ef` hoạt động đúng -> phải mount `/proc`
Điều kiện để PID namespace hoạt động
```bash
mount -t proc proc /proc
```

Sample command
```bash
go run phase4.go run ps -ef

go run phase4.go run /bin/bash
ps -ef
```

# Phase 5 - Thêm filesytem isolation: chroot rootfs
Giống Docker: mỗi container có rootfs riêng
```bash
syscall.Chroot("/rootfs")
os.Chdir("/")
```

Lúc này khi vào container:
```bash
ls /        -> rootfs
cat /etc/os-release -> OS khác
```



# Phase 6 - Thêm mount namespace (NEWNS)
Thêm flag mount namespace;
`Cloneflags: syscall.CLONE_NEWNS`

Và phải unshare đại loại:
```bash
syscall.Unshare(syscall.CLONE_NEWNS)
syscall.Mount("", "/", "", syscall.MS_REC|syscall.MS_PRIVATE, "")
```

# Phase 7 - Cgroups (pids) + fork bomb
- Tạo folder cho cgroup pids, ví dụ: `/sys/fs/cgroup/pids/mycontainer`
- Ghi giới hạn số process:
`ioutils.WriteFile("pid.max", []byte("20"), 0700)`

- Thêm current PID vào `cgroup.procs` để nói: "process thuộc groups này
`ioutils.WriteFile("cgroup.procs", []byte(strconv.Itoa(os.Getpid())), 0700)`

- Chạy fork bomb trong container
`:(){ :|:& };:`
