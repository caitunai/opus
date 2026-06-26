package cmd

import (
	"encoding/binary"
	"errors"
	"io"
	"log"
	"os"

	"github.com/hraban/opus"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// decodeCmd represents the decode command
var decodeCmd = &cobra.Command{
	Use:   "decode opusInputFile pcmOutputFile",
	Short: "Decode raw opus to raw pcm",
	Run: func(cmd *cobra.Command, args []string) {
		decode(cmd.Flags(), args[0], args[1])
	},
}

func init() {
	rootCmd.AddCommand(decodeCmd)

	decodeCmd.Flags().IntP("sample_rate", "s", 16000, "Sample rage of PCM audio")
	decodeCmd.Flags().IntP("channels", "c", 1, "Channels of PCM audio")
	decodeCmd.Flags().IntP("frame_bytes", "b", 40, "Bytes length of opus frame")
}

func decode(flags *pflag.FlagSet, inputFileName, outputFileName string) {
	sampleRate, err := flags.GetInt("sample_rate")
	if err != nil {
		log.Printf("Get sample rate err: %v\n", err)
		return
	}
	channels, err := flags.GetInt("channels")
	if err != nil {
		log.Printf("Get channels err: %v\n", err)
		return
	}
	frameSize, err := flags.GetInt("frame_bytes")
	if err != nil {
		log.Printf("Get frame bytes size err: %v\n", err)
		return
	}
	// 1. 打开输入的 Opus 裸流文件
	inputFile, err := os.Open(inputFileName)
	if err != nil {
		log.Printf("failed to open input file %s: %v\n", inputFileName, err)
		return
	}
	defer func(inputFile *os.File) {
		_ = inputFile.Close()
	}(inputFile)
	// 2. 创建输出的 PCM 文件
	outputFile, err := os.Create(outputFileName)
	if err != nil {
		log.Printf("failed to open output file %s: %v\n", outputFileName, err)
		return
	}
	defer func(outputFile *os.File) {
		_ = outputFile.Close()
	}(outputFile)

	// 4. 准备缓冲区
	// inputBuffer 用于存放每次读取的 40 字节
	inputBuffer := make([]byte, frameSize)

	// pcmBuffer 用于存放解码后的 int16 采样点
	// 5760 是 Opus 在 48kHz 下 120ms 的最大采样数，保证缓冲区绝对够大，避免 BUFFER_TOO_SMALL 错误
	pcmBuffer := make([]int16, 5760*channels)
	dec, err := opus.NewDecoder(sampleRate, channels)
	if err != nil {
		log.Println("create decoder failed", err)
	}
	log.Printf("Start decoding... \nInput: %s (read %d bytes/frame)\nOutput: %s\n", inputFileName, frameSize, outputFileName)

	frameCount := 0
	totalSamples := 0
	// 5. 循环读取并解码
	for {
		// 精确读取 40 个字节
		_, err := io.ReadFull(inputFile, inputBuffer)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				// 文件读取完毕（或最后剩余不足 40 字节断开）
				break
			}
			log.Printf("read file error: %v\n", err)
			return
		}

		// 执行解码，返回单声道样本数
		samplesDecoded, err := dec.Decode(inputBuffer, pcmBuffer)
		if err != nil {
			// 如果 40 字节中包含静音包或损坏包，可能会报错，这里打印错误并继续处理下一帧
			log.Printf("the %d frame failed decoded: %v，skip\n", frameCount+1, err)
			continue
		}

		// 实际总样本数 = 单声道样本数 * 声道数
		actualSamples := samplesDecoded * channels

		// 6. 将 []int16 转换为 小端序的 []byte 并写入文件
		// 每个 int16 采样点占用 2 个字节
		byteBuffer := make([]byte, actualSamples*2)
		for i := 0; i < actualSamples; i++ {
			binary.LittleEndian.PutUint16(byteBuffer[i*2:], uint16(pcmBuffer[i]))
		}

		// 写入到 PCM 文件中
		_, err = outputFile.Write(byteBuffer)
		if err != nil {
			log.Printf("failed to write pcm: %v\n", err)
			return
		}

		frameCount++
		totalSamples += actualSamples
	}

	log.Printf("\nDecode finished！\nTotal frames: %d \nPCM Samples: %d\nPCM file: %d bytes\n",
		frameCount, totalSamples, totalSamples*2)
}
