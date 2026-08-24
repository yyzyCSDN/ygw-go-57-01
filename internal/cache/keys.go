package cache

import (
	"fmt"
	"strconv"

	"github.com/cespare/xxhash/v2"

	"schemaregistry/internal/model"
)

// compatKey 生成兼容性结论缓存的键，前缀保留 schema 名称以便按名称失效。
func compatKey(schema string, number int, mode model.CompatMode) string {
	raw := strconv.Itoa(number) + "|" + mode.String()
	return "compat:" + schema + "|" + strconv.FormatUint(xxhash.Sum64String(raw), 16)
}

// validateKey 生成校验结果缓存的键。
func validateKey(schema string, number int, docHash uint64) string {
	raw := strconv.Itoa(number) + "|" + strconv.FormatUint(docHash, 16)
	return "validate:" + schema + "|" + strconv.FormatUint(xxhash.Sum64String(raw), 16)
}

// HashDoc 计算文档的稳定哈希，用于校验缓存键。
func HashDoc(doc map[string]any) uint64 {
	return xxhash.Sum64String(canonicalDoc(doc))
}

// canonicalDoc 把文档序列化为稳定文本。
func canonicalDoc(doc map[string]any) string {
	keys := make([]string, 0, len(doc))
	for key := range doc {
		keys = append(keys, key)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	out := "{"
	for index, key := range keys {
		if index > 0 {
			out += ","
		}
		out += key + "=" + scalarText(doc[key])
	}
	return out + "}"
}

func scalarText(value any) string {
	switch v := value.(type) {
	case string:
		return "s:" + v
	case bool:
		if v {
			return "b:1"
		}
		return "b:0"
	case int:
		return "i:" + strconv.Itoa(v)
	case int64:
		return "i:" + strconv.FormatInt(v, 10)
	case float64:
		return "f:" + strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return "o:" + strconv.FormatUint(xxhash.Sum64String(fmt.Sprintf("%#v", value)), 16)
	}
}
