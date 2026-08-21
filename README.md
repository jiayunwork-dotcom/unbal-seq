# unbal-seq

unbal-seq 是一个三相不对称对称分量（sequence components）计算器。它接受三相相量（有效值与相角）输入，输出零序 V0、正序 V1、负序 V2，并支持从序量反变换回三相；同时提供单相接地（SLG）故障的序网计算：给定 Z1、Z2、Z0 与故障前正序电压，输出故障电流与故障相电压跌落。变换统一使用 1/3 系数与 120° 旋转因子 a（正变换与反变换严格配对），平衡三相时负序与零序进容差为零、正序幅值等于相电压。输入边界：幅值必须为正且有限、三相缺一不可、相角必须有限；线电压模式（mode=line）要求零序为零，否则报错；故障阻抗幅值必须为正。非法输入一律返回带 error 字段的 JSON 错误体（HTTP 400），不做静默错值。

## 启动

```bash
go run . -http :8080
```

打开 http://localhost:8080 进入交互页面，或直接用 curl 调用 API。

## API

三个求解接口都是 POST，请求与响应均为 JSON。

### POST /api/to-seq

abc 相电压（或线电压）→ 序量。请求：

```json
{
  "mode": "phase",
  "phases": {
    "a": { "mag": 10000, "ang_deg": 0 },
    "b": { "mag": 10000, "ang_deg": -120 },
    "c": { "mag": 10000, "ang_deg": 120 }
  }
}
```

响应含 `seq`（zero/positive/negative 三个相量）与 `balance`（|V1|、|V2|、|V0| 与 balanced 标志）。

### POST /api/from-seq

序量 → abc 三相。请求：

```json
{
  "mode": "phase",
  "seq": {
    "zero": { "mag": 0, "ang_deg": 0 },
    "positive": { "mag": 10000, "ang_deg": 0 },
    "negative": { "mag": 0, "ang_deg": 0 }
  }
}
```

### POST /api/slg

单相接地故障。请求：

```json
{
  "fault_phase": "a",
  "z1": { "mag": 2, "ang_deg": 80 },
  "z2": { "mag": 2, "ang_deg": 80 },
  "z0": { "mag": 4, "ang_deg": 70 },
  "prefault_voltage": { "mag": 10000, "ang_deg": 0 }
}
```

响应含序电流（I0/I1/I2）、故障相电流、故障后三相电压与故障相电压跌落。阻抗幅值必须为正。

### GET /api/examples

返回两个内置算例 `balanced` 与 `open-b`，供页面一键加载。

## 算例

- `example/balanced.json`：正序 10 kV 相电压，V2/V0 ≈ 0。
- `example/open-b.json`：B 相开路类不对称，V2 明显非零。

curl 验证：

```bash
curl -s -X POST http://localhost:8080/api/to-seq \
  -H 'Content-Type: application/json' \
  --data-binary @example/balanced.json
```

非法输入示例（线电压带零序）：

```bash
curl -s -X POST http://localhost:8080/api/to-seq \
  -H 'Content-Type: application/json' \
  -d '{"mode":"line","phases":{"a":{"mag":10000,"ang_deg":0},"b":{"mag":10000,"ang_deg":-120},"c":{"mag":12000,"ang_deg":100}}}'
```

返回 HTTP 400 与 `{"error":"line voltage carries zero-sequence: ..."}`。

## 测试

```bash
go test ./...
```

## 实现

领域内核在 `internal/`：`phasor`（相量与 120° 旋转因子 a）、`seq`（正反变换、平衡、功率）、`fault`（单相接地）。`main.go` 只负责接线与静态页面托管。
