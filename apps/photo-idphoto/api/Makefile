.PHONY: run build deps

deps:
	go mod tidy

# 注意：onnxruntime_go 依赖 CGO 加载 onnxruntime 动态库。
# 生产构建（Linux）需在目标机本地构建或使用交叉编译工具链（CGO_ENABLED=1 + 对应 CC），
# 由部署脚本处理；本机 macOS arm64 默认 CGO 开启可直接 build。
build:
	mkdir -p bin
	go build -o bin/photo-api .

run: build
	./bin/photo-api -f etc/photo-api.yaml
