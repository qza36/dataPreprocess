package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	inputFiles := []string{"vofa+.csv", "data.csv"}
	inputFile := ""
	for _, f := range inputFiles {
		if _, err := os.Stat(f); err == nil {
			inputFile = f
			break
		}
	}

	if inputFile == "" {
		fmt.Println("错误: 请确保文件存在")
		fmt.Println("请按回车键退出...")
		fmt.Scanln()
		return
	}

	fmt.Printf("正在读取文件: %s ...\n", inputFile)

	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Println("无法打开文件:", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("读取 CSV 失败:", err)
		return
	}

	if len(records) < 2 {
		fmt.Println("数据行数不足，无法计算")
		return
	}

	header := records[0] // 第一行是标题
	rows := records[1:]  // 剩余是数据

	outputFile, err := os.Create("statistics_output.csv")
	if err != nil {
		fmt.Println("无法创建输出文件:", err)
		return
	}
	defer outputFile.Close()

	// 写入 UTF-8 BOM，防止 Windows Excel 打开乱码
	outputFile.WriteString("\xEF\xBB\xBF")

	writer := csv.NewWriter(outputFile)
	writer.Write([]string{"列名", "平均值", "方差", "标准差", "最大值", "最小值", "极差"})

	numCols := len(header)

	for j := 0; j < numCols; j++ {
		colName := header[j]
		var values []float64

		// 提取这一列的所有数值
		for _, row := range rows {
			if j < len(row) {
				// 尝试将字符串转为浮点数
				val, err := strconv.ParseFloat(row[j], 64)
				if err == nil {
					values = append(values, val)
				}
			}
		}
		if len(values) == 0 {
			continue
		}

		// 计算平均值
		sum := 0.0
		maxVal := values[0]
		minVal := values[0]

		for _, v := range values {
			sum += v
			if v > maxVal {
				maxVal = v
			}
			if v < minVal {
				minVal = v
			}
		}
		mean := sum / float64(len(values))

		// 计算方差 (Variance)
		varSum := 0.0
		for _, v := range values {
			varSum += math.Pow(v-mean, 2)
		}
		// 样本方差除以 n-1 (和 Pandas 默认行为一致)，总体方差除以 n
		variance := 0.0
		if len(values) > 1 {
			variance = varSum / float64(len(values)-1)
		}

		// 计算标准差 (Std Dev)
		stdDev := math.Sqrt(variance)
		// --- 数学计算结束 ---
		//保留两位小数输出
		record := []string{
			colName,
			fmt.Sprintf("%.2f", mean),
			fmt.Sprintf("%.2f", variance),
			fmt.Sprintf("%.2f", stdDev),
			fmt.Sprintf("%.2f", maxVal),
			fmt.Sprintf("%.2f", minVal),
			fmt.Sprintf("%.2f", maxVal-minVal),
		}
		writer.Write(record)
	}

	writer.Flush()
	fmt.Println("成功！统计结果已保存为 statistics_output.csv")

	fmt.Println("请按回车键退出...")
	fmt.Scanln()
}
