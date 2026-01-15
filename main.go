package main

import (
	"fmt"
	"go-capcut/internal/material"
	"go-capcut/internal/script"
	"go-capcut/internal/segment"
	"go-capcut/internal/srt"
	"go-capcut/internal/track"
	"go-capcut/internal/types"
	"path/filepath"
	"strings"
)

// SRT字幕条目
// type SrtEntry struct {
// 	ID    int
// 	Start int64 // 微秒
// 	End   int64 // 微秒
// 	Text  string
// }

// 解析SRT时间格式为微秒
// func parseSrtTime(timeStr string) (int64, error) {
// 	timeParts := strings.Split(timeStr, ",")
// 	hms := strings.Split(timeParts[0], ":")
// 	ms, _ := strconv.Atoi(timeParts[1])

// 	hour, _ := strconv.Atoi(hms[0])
// 	minute, _ := strconv.Atoi(hms[1])
// 	second, _ := strconv.Atoi(hms[2])

// 	totalMicros := int64(hour*3600+minute*60+second)*1000000 + int64(ms)*1000
// 	return totalMicros, nil
// }

// 解析SRT文件
// func parseSrtFile(filePath string) ([]SrtEntry, error) {
// 	file, err := os.Open(filePath)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer file.Close()

// 	var entries []SrtEntry
// 	scanner := bufio.NewScanner(file)

// 	currentEntry := SrtEntry{}
// 	state := 0 // 0: ID, 1: Time, 2: Text

// 	for scanner.Scan() {
// 		line := strings.TrimSpace(scanner.Text())

// 		if line == "" {
// 			if currentEntry.ID != 0 {
// 				entries = append(entries, currentEntry)
// 				currentEntry = SrtEntry{}
// 				state = 0
// 			}
// 			continue
// 		}

// 		switch state {
// 		case 0: // ID
// 			id, err := strconv.Atoi(line)
// 			if err != nil {
// 				continue
// 			}
// 			currentEntry.ID = id
// 			state = 1
// 		case 1: // Time
// 			timeParts := strings.Split(line, " --> ")
// 			if len(timeParts) == 2 {
// 				start, err1 := parseSrtTime(timeParts[0])
// 				end, err2 := parseSrtTime(timeParts[1])
// 				if err1 == nil && err2 == nil {
// 					currentEntry.Start = start
// 					currentEntry.End = end
// 				}
// 			}
// 			state = 2
// 		case 2: // Text
// 			if currentEntry.Text == "" {
// 				currentEntry.Text = line
// 			} else {
// 				currentEntry.Text += "\n" + line
// 			}
// 		}
// 	}

// 	// 添加最后一个条目
// 	if currentEntry.ID != 0 {
// 		entries = append(entries, currentEntry)
// 	}

// 	return entries, nil
// }

func main() {
	audioDuration := int64(30063492) // 音频长度约为30.06秒 (30063492微秒)

	// 获取图片文件
	imageDir, _ := filepath.Abs("./input/幽灵客栈/chapter_07/")
	sceneFiles := []string{"scene_01.png", "scene_02.png", "scene_03.png", "scene_04.png", "scene_05.png"}

	// 创建草稿文件 (1080x1920 竖屏视频)
	sf, err := script.NewScriptFile(1080, 1920, 30) // 宽度、高度、帧率
	if err != nil {
		fmt.Printf("创建草稿文件失败: %v\n", err)
		return
	}

	// 设置草稿的基本信息
	sf.Duration = audioDuration

	// 计算每个图片的显示时间（平均分配音频总时长）
	numScenes := len(sceneFiles)
	sceneDuration := audioDuration / int64(numScenes)

	// 添加图片素材到草稿
	for _, sceneFile := range sceneFiles {
		fullPath := filepath.Join(imageDir, sceneFile)
		absPath, _ := filepath.Abs(fullPath) // 使用绝对路径
		videoMaterial, err := material.NewVideoMaterial(
			material.MaterialTypePhoto, // 静态图片
			&fullPath,                  // 文件路径 (绝对路径用于文件验证)
			&absPath,                   // 替换路径 (绝对路径用于JSON输出)
			&sceneFile,                 // 素材名称
			nil,                        // 远程URL
			nil,                        // 裁剪设置
			nil,                        // 时长
			nil,                        // 宽度
			nil,                        // 高度
		)
		if err != nil {
			fmt.Printf("创建视频素材失败: %v\n", err)
			continue
		}
		sf.AddMaterial(videoMaterial)
	}

	// 添加音频素材到草稿
	audioPath := filepath.Join(imageDir, "chapter_07.wav")
	audioAbsPath, _ := filepath.Abs(audioPath) // 使用绝对路径
	audioMaterial, err := material.NewAudioMaterial(
		&audioPath,                             // 文件路径 (绝对路径用于文件验证)
		&audioAbsPath,                          // 替换路径 (绝对路径用于JSON输出)
		stringPtr("chapter_07"),                // 素材名称
		nil,                                    // 远程URL
		float64Ptr(float64(audioDuration)/1e6), // 时长（秒）
	)
	if err != nil {
		fmt.Printf("创建音频素材失败: %v\n", err)
	} else {
		sf.AddMaterial(audioMaterial)
	}

	// 创建视频轨道
	videoTrackName := stringPtr("视频轨道")
	sf.AddTrack(track.TrackTypeVideo, videoTrackName)

	// 获取视频轨道并添加片段
	videoTrack, err := sf.GetTrack("video", videoTrackName)
	if err != nil {
		fmt.Printf("获取视频轨道失败: %v\n", err)
	} else {
		// 添加图片片段到视频轨道
		for i, sceneFile := range sceneFiles {
			startTime := int64(i) * sceneDuration
			endTime := startTime + sceneDuration

			// 确保最后一张图片精确结束于音频末尾
			if i == numScenes-1 {
				endTime = audioDuration
			}

			sourceTimeRange := types.NewTimerange(startTime, endTime-startTime)
			targetTimeRange := types.NewTimerange(startTime, endTime-startTime)

			// 查找对应的素材ID
			var materialID string
			for _, videoMat := range sf.Materials.Videos {
				if strings.Contains(videoMat.MaterialName, sceneFile) {
					materialID = videoMat.MaterialID
					break
				}
			}

			if materialID != "" {
				videoSegment := segment.NewVideoSegment(
					materialID,      // materialID
					sourceTimeRange, // sourceTimerange
					targetTimeRange, // targetTimerange
					1.0,             // speed
					1.0,             // volume
					nil,             // clipSettings
				)

				videoTrack.AddSegment(videoSegment)
			}
		}
	}

	// 创建音频轨道
	audioTrackName := stringPtr("音频轨道")
	sf.AddTrack(track.TrackTypeAudio, audioTrackName)

	// 获取音频轨道并添加音频片段
	audioTrack, err := sf.GetTrack("audio", audioTrackName)
	if err != nil {
		fmt.Printf("获取音频轨道失败: %v\n", err)
	} else {
		// 查找音频素材ID
		var audioMaterialID string
		for _, audioMat := range sf.Materials.Audios {
			if strings.Contains(audioMat.MaterialName, "chapter_07") {
				audioMaterialID = audioMat.MaterialID
				break
			}
		}

		if audioMaterialID != "" {
			audioSegment := segment.NewAudioSegment(
				audioMaterialID,                      // materialID
				types.NewTimerange(0, audioDuration), // targetTimerange - 整个音频时长
				nil,                                  // sourceTimerange
				1.0,                                  // speed
				1.0,                                  // volume
			)

			audioTrack.AddSegment(audioSegment)
		}
	}

	// 创建文本轨道和字幕
	textTrackName := stringPtr("字幕轨道")
	sf.AddTrack(track.TrackTypeText, textTrackName)

	// 获取文本轨道并添加字幕片段
	textTrack, err := sf.GetTrack("text", textTrackName)
	if err != nil {
		fmt.Printf("获取文本轨道失败: %v\n", err)
	} else {
		// 解析字幕文件
		srtEntries, err := srt.ParseSrtFile(filepath.Join(imageDir, "chapter_07.srt"))
		if err != nil {
			fmt.Printf("解析字幕文件失败: %v\n", err)
		} else {
			for _, entry := range srtEntries {
				// 创建文本样式
				textStyle := segment.NewTextStyle()
				textStyle.Size = 24.0
				textStyle.Color = [3]float64{1.0, 1.0, 1.0} // 白色
				textStyle.Bold = true
				textStyle.Align = 1 // 居中对齐

				// 创建ClipSettings来设置字幕位置，使其显示在画面下方
				clipSettings := segment.NewClipSettingsWithParams(
					1.0,   // alpha
					0.0,   // rotation
					1.0,   // scaleX
					1.0,   // scaleY
					0.0,   // transformX
					-0.8,  // transformY - 负值使字幕靠下显示
					false, // flipH
					false, // flipV
				)

				// 创建文本片段
				textSegment := segment.NewTextSegment(
					entry.Text, // text
					types.NewTimerange(entry.Start, entry.End-entry.Start), // targetTimerange
					"",           // font (空字符串使用默认字体)
					textStyle,    // style
					clipSettings, // clipSettings - 添加位置设置
				)

				textTrack.AddSegment(textSegment)
			}
		}
	}

	// 将草稿内容写入文件
	outputPath := "./output_draft.json"
	err = sf.Dump(outputPath)
	if err != nil {
		fmt.Printf("保存草稿文件失败: %v\n", err)
		return
	}

	fmt.Printf("剪映草稿文件已生成: %s\n", outputPath)
	fmt.Println("请将草稿文件和素材文件一起移动到剪映项目目录中使用")
}
