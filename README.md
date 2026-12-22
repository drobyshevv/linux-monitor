# Linux Monitor

Простой CLI-монитор системных ресурсов Linux, написанный на Go.

## Возможности

- CPU — загрузка процессора.
- RAM — использование оперативной памяти.
- Filesystem — общее, свободное и доступное место на диске.

## Demo

![Linux Monitor Demo](./assets/demo.gif)

## Запуск

```bash
git clone git@github.com:drobyshevv/linux-monitor.git
cd linux-monitor
go run ./cmd
```
## Требования:
- OS Linux.
- Go 1.27 или новее.