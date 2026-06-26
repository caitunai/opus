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

// encodeCmd represents the encode command
var encodeCmd = &cobra.Command{
	Use:   "encode pcmInputFile opusOutputFile",
	Short: "Encode raw pcm to opus",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		encode(cmd.Flags(), args[0], args[1])
	},
}

func init() {
	rootCmd.AddCommand(encodeCmd)

	encodeCmd.Flags().IntP("sample_rate", "s", 16000, "Sample rage of PCM audio")
	encodeCmd.Flags().IntP("channels", "c", 1, "Channels of PCM audio")
	encodeCmd.Flags().IntP("frame_bytes", "b", 40, "Bytes length of opus frame")
	encodeCmd.Flags().IntP("frame_dur", "d", 20, "Duration of opus frame")
	encodeCmd.Flags().IntP("bitrate", "r", 16000, "Bitrate of opus frame")
}

func encode(flags *pflag.FlagSet, inputFileName, outputFileName string) {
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
	frameDur, err := flags.GetInt("frame_dur")
	if err != nil {
		log.Printf("Get frame duration err: %v\n", err)
		return
	}
	frameSize, err := flags.GetInt("frame_bytes")
	if err != nil {
		log.Printf("Get frame bytes size err: %v\n", err)
		return
	}
	bitrate, err := flags.GetInt("bitrate")
	if err != nil {
		log.Printf("Get bitrate err: %v\n", err)
		return
	}
	// 1. 打开输入的 PCM 文件
	inputFile, err := os.Open(inputFileName)
	if err != nil {
		log.Printf("open input file error: %v\n", err)
		return
	}
	defer func(inputFile *os.File) {
		_ = inputFile.Close()
	}(inputFile)

	// 2. 创建输出的 Opus 文件
	outputFile, err := os.Create(outputFileName)
	if err != nil {
		log.Printf("create output fail error: %v\n", err)
		return
	}
	defer func(outputFile *os.File) {
		_ = outputFile.Close()
	}(outputFile)
	// 3. 初始化 Opus 编码器
	// 使用 AppVoIP 适合语音，AppAudio 适合音乐
	encoder, err := opus.NewEncoder(sampleRate, channels, opus.AppVoIP)
	if err != nil {
		log.Printf("create encoder error: %v\n", err)
		return
	}

	// 4. 【核心配置】强制设置固定码率 (CBR)
	// 计算得出 40字节/20ms 对应 16000 bps 的码率
	err = encoder.SetBitrate(bitrate)
	if err != nil {
		log.Printf("set bitrate failed: %v\n", err)
		return
	}
	// 关闭 VBR (Variable Bitrate)，开启 CBR (Constant Bitrate)
	err = encoder.SetVBR(false)
	if err != nil {
		log.Printf("enable CBR model error: %v\n", err)
		return
	}

	samplesPerFrame := sampleRate * frameDur / 1000
	// 每个 int16 占 2 字节，320 * 2 = 640 字节
	pcmBytesPerFrame := samplesPerFrame * 2

	// 5. 准备缓冲区
	pcmByteBuffer := make([]byte, pcmBytesPerFrame)   // 接收 640 字节 PCM
	pcmSampleBuffer := make([]int16, samplesPerFrame) // 转换成 320 个 int16

	// 为了防止极端情况下编码器溢出报错，我们分配稍大一点的临时 buffer
	tmpOpusBuffer := make([]byte, 256)

	log.Printf("Start encoding... \nInput: %s (16kHz, Mono, 20ms)\nOutput: %s (Fixed 40 byte/frame)\n", inputFileName, outputFileName)

	frameCount := 0

	for {
		// 每次精确读取 640 字节的 PCM 原始数据
		_, err := io.ReadFull(inputFile, pcmByteBuffer)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break // 读取完毕
			}
			log.Printf("read PCM failed: %v\n", err)
			return
		}

		// 将 byte 转换为 int16
		for i := 0; i < samplesPerFrame; i++ {
			pcmSampleBuffer[i] = int16(binary.LittleEndian.Uint16(pcmByteBuffer[i*2 : i*2+2]))
		}

		// 执行编码
		n, err := encoder.Encode(pcmSampleBuffer, tmpOpusBuffer)
		if err != nil {
			log.Printf("encode %d frame failed: %v\n", frameCount+1, err)
			return
		}

		// 6. 【对齐处理】强行规范化为 40 字节
		// 在 CBR 16kbps 下，n 绝大多数情况下刚好等于 40。
		// 如果遇到极其罕见的静音包导致 n < 40，我们通过补 0 确保输出严格等于 40 字节。
		finalOpusFrame := make([]byte, frameSize)
		copy(finalOpusFrame, tmpOpusBuffer[:n])

		// 写入到输出文件
		_, err = outputFile.Write(finalOpusFrame)
		if err != nil {
			log.Printf("write file failed: %v\n", err)
			return
		}

		frameCount++
	}
}
