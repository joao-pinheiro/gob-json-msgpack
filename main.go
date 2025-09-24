package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

// Small256 represents a struct of approximately 256 bytes
type Small256 struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsActive    bool      `json:"is_active"`
	Score       float64   `json:"score"`
	Tags        []string  `json:"tags"`
	Metadata    string    `json:"metadata"`
	Description string    `json:"description"`
}

// Medium1024 represents a struct of approximately 1024 bytes
type Medium1024 struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsActive    bool      `json:"is_active"`
	Score       float64   `json:"score"`
	Tags        []string  `json:"tags"`
	Metadata    string    `json:"metadata"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	Properties  map[string]interface{} `json:"properties"`
	Categories  []string  `json:"categories"`
	Comments    []string  `json:"comments"`
	Settings    string    `json:"settings"`
}

// Large4096 represents a struct of approximately 4096 bytes
type Large4096 struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsActive    bool      `json:"is_active"`
	Score       float64   `json:"score"`
	Tags        []string  `json:"tags"`
	Metadata    string    `json:"metadata"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	Properties  map[string]interface{} `json:"properties"`
	Categories  []string  `json:"categories"`
	Comments    []string  `json:"comments"`
	Settings    string    `json:"settings"`
	LargeText1  string    `json:"large_text_1"`
	LargeText2  string    `json:"large_text_2"`
	LargeText3  string    `json:"large_text_3"`
	Numbers     []float64 `json:"numbers"`
	Attributes  map[string]string `json:"attributes"`
	History     []string  `json:"history"`
	References  []int64   `json:"references"`
}

func main() {
	fmt.Println("JSON vs GOB Encoding/Decoding Benchmark")
	fmt.Println("=======================================")

	// Run benchmarks
	runBenchmarks()
}

func runBenchmarks() {
	fmt.Println("Running benchmarks...")

	// Create test data
	small := createSmall256()
	medium := createMedium1024()
	large := createLarge4096()

	// Benchmark Small256
	fmt.Println("\n256-byte struct benchmarks:")
	fmt.Println("Encoding:")
	benchmarkJSONEncode256(small)
	benchmarkGOBEncode256(small)
	benchmarkMsgPackEncode256(small)
	fmt.Println("Decoding:")
	benchmarkJSONDecode256(small)
	benchmarkGOBDecode256(small)
	benchmarkMsgPackDecode256(small)
	fmt.Println("Combined (encode + decode):")
	benchmarkJSON256(small)
	benchmarkGOB256(small)
	benchmarkMsgPack256(small)

	// Benchmark Medium1024
	fmt.Println("\n1024-byte struct benchmarks:")
	fmt.Println("Encoding:")
	benchmarkJSONEncode1024(medium)
	benchmarkGOBEncode1024(medium)
	benchmarkMsgPackEncode1024(medium)
	fmt.Println("Decoding:")
	benchmarkJSONDecode1024(medium)
	benchmarkGOBDecode1024(medium)
	benchmarkMsgPackDecode1024(medium)
	fmt.Println("Combined (encode + decode):")
	benchmarkJSON1024(medium)
	benchmarkGOB1024(medium)
	benchmarkMsgPack1024(medium)

	// Benchmark Large4096
	fmt.Println("\n4096-byte struct benchmarks:")
	fmt.Println("Encoding:")
	benchmarkJSONEncode4096(large)
	benchmarkGOBEncode4096(large)
	benchmarkMsgPackEncode4096(large)
	fmt.Println("Decoding:")
	benchmarkJSONDecode4096(large)
	benchmarkGOBDecode4096(large)
	benchmarkMsgPackDecode4096(large)
	fmt.Println("Combined (encode + decode):")
	benchmarkJSON4096(large)
	benchmarkGOB4096(large)
	benchmarkMsgPack4096(large)
}

// Data creation functions
func createSmall256() Small256 {
	return Small256{
		ID:          12345,
		Name:        "John Doe Smith Johnson Williams Brown",
		Email:       "john.doe.smith.johnson.williams@example.com",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsActive:    true,
		Score:       98.7654321,
		Tags:        []string{"tag1", "tag2", "tag3", "tag4", "tag5"},
		Metadata:    "This is some metadata information for the struct",
		Description: "A detailed description of the object with sufficient length to reach target size",
	}
}

func createMedium1024() Medium1024 {
	return Medium1024{
		ID:          12345,
		Name:        "John Doe Smith Johnson Williams Brown Taylor Anderson",
		Email:       "john.doe.smith.johnson.williams.brown.taylor@example.com",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsActive:    true,
		Score:       98.7654321,
		Tags:        []string{"tag1", "tag2", "tag3", "tag4", "tag5", "tag6", "tag7", "tag8"},
		Metadata:    "This is some extended metadata information for the medium struct with more details and longer text content",
		Description: "A very detailed description of the object with sufficient length to reach the target size of approximately 1024 bytes",
		Content:     "This is the main content area with substantial text to increase the struct size. It contains information about the object and its properties, usage instructions, and other relevant details that would be found in a real-world application.",
		Properties: map[string]interface{}{
			"prop1": "value1",
			"prop2": 42,
			"prop3": true,
			"prop4": 3.14159,
		},
		Categories: []string{"category1", "category2", "category3", "category4"},
		Comments:   []string{"Comment one", "Comment two", "Comment three"},
		Settings:   "Configuration settings and preferences stored as JSON string",
	}
}

func createLarge4096() Large4096 {
	return Large4096{
		ID:          12345,
		Name:        "John Doe Smith Johnson Williams Brown Taylor Anderson Wilson Garcia Martinez",
		Email:       "john.doe.smith.johnson.williams.brown.taylor.anderson.wilson@example.com",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsActive:    true,
		Score:       98.7654321,
		Tags:        []string{"tag1", "tag2", "tag3", "tag4", "tag5", "tag6", "tag7", "tag8", "tag9", "tag10", "tag11", "tag12"},
		Metadata:    "This is some very extensive metadata information for the large struct with comprehensive details, specifications, and configuration data",
		Description: "An extremely detailed description of the object with sufficient length to reach the target size of approximately 4096 bytes. This description includes comprehensive information about the object's purpose, functionality, usage patterns, and implementation details.",
		Content:     "This is the main content area with very substantial text content designed to significantly increase the struct size. It contains extensive information about the object and its properties, detailed usage instructions, comprehensive documentation, troubleshooting guides, and other relevant details that would be found in a real-world enterprise application. The content spans multiple paragraphs and covers various aspects of the system including performance characteristics, security considerations, maintenance procedures, and integration guidelines.",
		Properties: map[string]interface{}{
			"prop1": "value1",
			"prop2": 42,
			"prop3": true,
			"prop4": 3.14159,
			"prop5": "extended value with more text",
			"prop6": []string{"array", "of", "values"},
			"prop7": map[string]string{"nested": "object", "with": "properties"},
		},
		Categories: []string{"category1", "category2", "category3", "category4", "category5", "category6", "category7", "category8"},
		Comments:   []string{"First detailed comment", "Second comprehensive comment", "Third extensive comment", "Fourth elaborate comment"},
		Settings:   "Extensive configuration settings and preferences stored as detailed JSON string with multiple options and parameters",
		LargeText1: "First large text field containing substantial content designed to increase the overall size of the structure. This field represents a significant portion of textual data that might be stored in a real application such as article content, documentation, or user-generated content.",
		LargeText2: "Second large text field with additional substantial content to further increase the structure size. This represents another block of textual data that adds to the overall footprint of the data structure being serialized and deserialized.",
		LargeText3: "Third large text field completing the set of substantial text content. This final text block ensures that the overall structure reaches the target size of approximately 4096 bytes when serialized.",
		Numbers:    []float64{1.1, 2.2, 3.3, 4.4, 5.5, 6.6, 7.7, 8.8, 9.9, 10.10, 11.11, 12.12, 13.13, 14.14, 15.15},
		Attributes: map[string]string{
			"attr1": "First attribute value",
			"attr2": "Second attribute value",
			"attr3": "Third attribute value",
			"attr4": "Fourth attribute value",
			"attr5": "Fifth attribute value",
		},
		History:    []string{"Event 1", "Event 2", "Event 3", "Event 4", "Event 5", "Event 6", "Event 7", "Event 8"},
		References: []int64{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000},
	}
}

// JSON encoding/decoding functions
func encodeJSON(data interface{}) ([]byte, error) {
	return json.Marshal(data)
}

func decodeJSON(data []byte, target interface{}) error {
	return json.Unmarshal(data, target)
}

// GOB encoding/decoding functions
func encodeGOB(data interface{}) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	err := encoder.Encode(data)
	return buffer.Bytes(), err
}

func decodeGOB(data []byte, target interface{}) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)
	return decoder.Decode(target)
}

// MessagePack encoding/decoding functions
func encodeMsgPack(data interface{}) ([]byte, error) {
	return msgpack.Marshal(data)
}

func decodeMsgPack(data []byte, target interface{}) error {
	return msgpack.Unmarshal(data, target)
}

// Encoding benchmark functions for Small256
func benchmarkJSONEncode256(data Small256) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeJSON(data)
		}
	})

	encoded, _ := encodeJSON(data)
	fmt.Printf("JSON 256B Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkGOBEncode256(data Small256) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeGOB(data)
		}
	})

	encoded, _ := encodeGOB(data)
	fmt.Printf("GOB 256B Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// Decoding benchmark functions for Small256
func benchmarkJSONDecode256(data Small256) {
	encoded, _ := encodeJSON(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Small256
			_ = decodeJSON(encoded, &decoded)
		}
	})

	fmt.Printf("JSON 256B Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

func benchmarkGOBDecode256(data Small256) {
	encoded, _ := encodeGOB(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Small256
			_ = decodeGOB(encoded, &decoded)
		}
	})

	fmt.Printf("GOB 256B Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

// Combined benchmark functions for Small256
func benchmarkJSON256(data Small256) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeJSON(data)
			var decoded Small256
			_ = decodeJSON(encoded, &decoded)
		}
	})

	encoded, _ := encodeJSON(data)
	fmt.Printf("JSON 256B Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkGOB256(data Small256) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeGOB(data)
			var decoded Small256
			_ = decodeGOB(encoded, &decoded)
		}
	})

	encoded, _ := encodeGOB(data)
	fmt.Printf("GOB 256B Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// MessagePack benchmark functions for Small256
func benchmarkMsgPackEncode256(data Small256) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeMsgPack(data)
		}
	})

	encoded, _ := encodeMsgPack(data)
	fmt.Printf("MsgPack 256B Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkMsgPackDecode256(data Small256) {
	encoded, _ := encodeMsgPack(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Small256
			_ = decodeMsgPack(encoded, &decoded)
		}
	})

	fmt.Printf("MsgPack 256B Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

func benchmarkMsgPack256(data Small256) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeMsgPack(data)
			var decoded Small256
			_ = decodeMsgPack(encoded, &decoded)
		}
	})

	encoded, _ := encodeMsgPack(data)
	fmt.Printf("MsgPack 256B Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// Encoding benchmark functions for Medium1024
func benchmarkJSONEncode1024(data Medium1024) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeJSON(data)
		}
	})

	encoded, _ := encodeJSON(data)
	fmt.Printf("JSON 1KB Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkGOBEncode1024(data Medium1024) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeGOB(data)
		}
	})

	encoded, _ := encodeGOB(data)
	fmt.Printf("GOB 1KB Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// Decoding benchmark functions for Medium1024
func benchmarkJSONDecode1024(data Medium1024) {
	encoded, _ := encodeJSON(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Medium1024
			_ = decodeJSON(encoded, &decoded)
		}
	})

	fmt.Printf("JSON 1KB Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

func benchmarkGOBDecode1024(data Medium1024) {
	encoded, _ := encodeGOB(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Medium1024
			_ = decodeGOB(encoded, &decoded)
		}
	})

	fmt.Printf("GOB 1KB Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

// Combined benchmark functions for Medium1024
func benchmarkJSON1024(data Medium1024) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeJSON(data)
			var decoded Medium1024
			_ = decodeJSON(encoded, &decoded)
		}
	})

	encoded, _ := encodeJSON(data)
	fmt.Printf("JSON 1KB Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkGOB1024(data Medium1024) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeGOB(data)
			var decoded Medium1024
			_ = decodeGOB(encoded, &decoded)
		}
	})

	encoded, _ := encodeGOB(data)
	fmt.Printf("GOB 1KB Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// MessagePack benchmark functions for Medium1024
func benchmarkMsgPackEncode1024(data Medium1024) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeMsgPack(data)
		}
	})

	encoded, _ := encodeMsgPack(data)
	fmt.Printf("MsgPack 1KB Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkMsgPackDecode1024(data Medium1024) {
	encoded, _ := encodeMsgPack(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Medium1024
			_ = decodeMsgPack(encoded, &decoded)
		}
	})

	fmt.Printf("MsgPack 1KB Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

func benchmarkMsgPack1024(data Medium1024) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeMsgPack(data)
			var decoded Medium1024
			_ = decodeMsgPack(encoded, &decoded)
		}
	})

	encoded, _ := encodeMsgPack(data)
	fmt.Printf("MsgPack 1KB Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// Encoding benchmark functions for Large4096
func benchmarkJSONEncode4096(data Large4096) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeJSON(data)
		}
	})

	encoded, _ := encodeJSON(data)
	fmt.Printf("JSON 4KB Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkGOBEncode4096(data Large4096) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeGOB(data)
		}
	})

	encoded, _ := encodeGOB(data)
	fmt.Printf("GOB 4KB Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// Decoding benchmark functions for Large4096
func benchmarkJSONDecode4096(data Large4096) {
	encoded, _ := encodeJSON(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Large4096
			_ = decodeJSON(encoded, &decoded)
		}
	})

	fmt.Printf("JSON 4KB Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

func benchmarkGOBDecode4096(data Large4096) {
	encoded, _ := encodeGOB(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Large4096
			_ = decodeGOB(encoded, &decoded)
		}
	})

	fmt.Printf("GOB 4KB Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

// Combined benchmark functions for Large4096
func benchmarkJSON4096(data Large4096) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeJSON(data)
			var decoded Large4096
			_ = decodeJSON(encoded, &decoded)
		}
	})

	encoded, _ := encodeJSON(data)
	fmt.Printf("JSON 4KB Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkGOB4096(data Large4096) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeGOB(data)
			var decoded Large4096
			_ = decodeGOB(encoded, &decoded)
		}
	})

	encoded, _ := encodeGOB(data)
	fmt.Printf("GOB 4KB Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

// MessagePack benchmark functions for Large4096
func benchmarkMsgPackEncode4096(data Large4096) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = encodeMsgPack(data)
		}
	})

	encoded, _ := encodeMsgPack(data)
	fmt.Printf("MsgPack 4KB Encode - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}

func benchmarkMsgPackDecode4096(data Large4096) {
	encoded, _ := encodeMsgPack(data)
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var decoded Large4096
			_ = decodeMsgPack(encoded, &decoded)
		}
	})

	fmt.Printf("MsgPack 4KB Decode - Time: %v, Ops: %d, ns/op: %d\n",
		result.T, result.N, result.NsPerOp())
}

func benchmarkMsgPack4096(data Large4096) {
	result := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			encoded, _ := encodeMsgPack(data)
			var decoded Large4096
			_ = decodeMsgPack(encoded, &decoded)
		}
	})

	encoded, _ := encodeMsgPack(data)
	fmt.Printf("MsgPack 4KB Combined - Size: %d bytes, Time: %v, Ops: %d, ns/op: %d\n",
		len(encoded), result.T, result.N, result.NsPerOp())
}