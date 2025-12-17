package services

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// EncodingService 处理文件编码转换
type EncodingService struct{}

// NewEncodingService 创建编码服务实例
func NewEncodingService() *EncodingService {
	return &EncodingService{}
}

// ConvertToUTF8 将数据从指定编码转换为 UTF-8
func (es *EncodingService) ConvertToUTF8(data []byte, sourceEncoding string) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}

	// 移除 BOM（如果存在）
	data = es.removeBOM(data)

	var decoder *encoding.Decoder

	switch sourceEncoding {
	case "UTF-8":
		return data, nil // 已经是 UTF-8
	case "GBK":
		decoder = simplifiedchinese.GBK.NewDecoder()
	case "GB18030":
		decoder = simplifiedchinese.GB18030.NewDecoder()
	case "GB2312":
		decoder = simplifiedchinese.HZGB2312.NewDecoder()
	default:
		return nil, fmt.Errorf("unsupported encoding: %s", sourceEncoding)
	}

	reader := transform.NewReader(bytes.NewReader(data), decoder)
	result, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to UTF-8: %w", err)
	}

	return result, nil
}

// ConvertFromUTF8 将 UTF-8 数据转换为指定编码
func (es *EncodingService) ConvertFromUTF8(data []byte, targetEncoding string) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}

	var encoder *encoding.Encoder

	switch targetEncoding {
	case "UTF-8":
		return data, nil // 已经是 UTF-8
	case "GBK":
		encoder = simplifiedchinese.GBK.NewEncoder()
	case "GB18030":
		encoder = simplifiedchinese.GB18030.NewEncoder()
	case "GB2312":
		encoder = simplifiedchinese.HZGB2312.NewEncoder()
	default:
		return nil, fmt.Errorf("unsupported encoding: %s", targetEncoding)
	}

	reader := transform.NewReader(bytes.NewReader(data), encoder)
	result, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to convert from UTF-8: %w", err)
	}

	return result, nil
}

// DetectEncoding 自动检测文件编码（简单实现）
func (es *EncodingService) DetectEncoding(data []byte) string {
	if len(data) == 0 {
		return "UTF-8"
	}

	// 检测 UTF-8 BOM
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return "UTF-8"
	}

	// 检测 UTF-16 BOM
	if len(data) >= 2 {
		if data[0] == 0xFF && data[1] == 0xFE {
			return "UTF-16LE"
		}
		if data[0] == 0xFE && data[1] == 0xFF {
			return "UTF-16BE"
		}
	}

	// 尝试作为 UTF-8 解码
	if es.isValidUTF8(data) {
		return "UTF-8"
	}

	// 默认尝试 GBK（中文环境）
	return "GBK"
}

// isValidUTF8 检查数据是否为有效的 UTF-8
func (es *EncodingService) isValidUTF8(data []byte) bool {
	// 尝试解码
	decoder := unicode.UTF8.NewDecoder()
	reader := transform.NewReader(bytes.NewReader(data), decoder)
	_, err := io.ReadAll(reader)
	return err == nil
}

// removeBOM 移除 BOM（Byte Order Mark）
func (es *EncodingService) removeBOM(data []byte) []byte {
	// UTF-8 BOM: EF BB BF
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}

	// UTF-16 LE BOM: FF FE
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		return data[2:]
	}

	// UTF-16 BE BOM: FE FF
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		return data[2:]
	}

	return data
}

// ValidateEncoding 验证编码名称是否支持
func (es *EncodingService) ValidateEncoding(encodingName string) error {
	supportedEncodings := []string{"UTF-8", "GBK", "GB18030", "GB2312"}

	for _, supported := range supportedEncodings {
		if encodingName == supported {
			return nil
		}
	}

	return errors.New("unsupported encoding: " + encodingName)
}

// GetSupportedEncodings 返回支持的编码列表
func (es *EncodingService) GetSupportedEncodings() []string {
	return []string{"UTF-8", "GBK", "GB18030", "GB2312"}
}
