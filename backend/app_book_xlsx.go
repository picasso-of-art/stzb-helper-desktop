package main

// app_book_xlsx.go —— 主公簿导出 xlsx
//
// 不引第三方库：直接按 OOXML 最小结构打包（zip + XML），Excel 能正常打开。

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"stzbHelper/global"
	"stzbHelper/model"
)

// 州 id -> 州名（游戏内部编号）
var zhouNames = map[int]string{
	1:  "司隶",
	2:  "兖州",
	3:  "豫州",
	4:  "雍州",
	5:  "冀州",
	6:  "青州",
	7:  "徐州",
	8:  "扬州",
	9:  "并州",
	10: "凉州",
	11: "益州",
	12: "幽州",
	13: "荆州",
}

func zhouName(id int) string {
	if n, ok := zhouNames[id]; ok {
		return n
	}
	return ""
}

func xmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

// cell 生成一个内联字符串单元格
func cellStr(ref, val string) string {
	if val == "" {
		return fmt.Sprintf(`<c r="%s"/>`, ref)
	}
	return fmt.Sprintf(`<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, xmlEscape(val))
}

func cellNum(ref string, val int64) string {
	return fmt.Sprintf(`<c r="%s"><v>%d</v></c>`, ref, val)
}

func colName(i int) string {
	// 0 -> A, 25 -> Z, 26 -> AA
	name := ""
	for i >= 0 {
		name = string(rune('A'+i%26)) + name
		i = i/26 - 1
	}
	return name
}

// ExportBookXlsx 把主公簿记录导出为 xlsx，返回文件路径。
func (a *App) ExportBookXlsx() string {
	if db == nil {
		return responseError("请先选择数据库")
	}

	var rows []model.PlayerBook
	if err := db.Order("power DESC, role_name ASC").Find(&rows).Error; err != nil {
		return responseError("查询失败: " + err.Error())
	}
	if len(rows) == 0 {
		return responseError("还没有采集到数据")
	}

	headers := []string{"角色名", "同盟", "所在州", "势力", "主城坐标", "最高武勋", "历史最高势力", "赛季数", "IP地区", "采集时间"}

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sb.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	sb.WriteString(`<sheetData>`)

	// 表头
	sb.WriteString(`<row r="1">`)
	for i, h := range headers {
		sb.WriteString(cellStr(colName(i)+"1", h))
	}
	sb.WriteString(`</row>`)

	for idx, r := range rows {
		n := idx + 2
		sb.WriteString(fmt.Sprintf(`<row r="%d">`, n))
		vals := []string{
			r.RoleName,
			r.AllianceName,
			zhouName(r.Zhou),
			"",
			r.MainCity,
			"",
			"",
			"",
			r.Region,
			time.Unix(r.UpdatedAt, 0).Format("2006-01-02 15:04"),
		}
		for i, v := range vals {
			ref := colName(i) + fmt.Sprint(n)
			switch i {
			case 3: // 势力
				sb.WriteString(cellNum(ref, int64(r.Power)))
			case 5: // 最高武勋
				sb.WriteString(cellNum(ref, int64(r.MaxWu)))
			case 6: // 历史最高势力
				sb.WriteString(cellNum(ref, int64(r.MaxPower)))
			case 7: // 赛季数
				sb.WriteString(cellNum(ref, int64(r.SeasonCount)))
			default:
				sb.WriteString(cellStr(ref, v))
			}
		}
		sb.WriteString(`</row>`)
	}

	sb.WriteString(`</sheetData></worksheet>`)

	sheetXML := sb.String()

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`

	rootRels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`

	workbook := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="主公簿" sheetId="1" r:id="rId1"/></sheets>
</workbook>`

	workbookRels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`

	exe, err := os.Executable()
	if err != nil {
		return responseError("无法定位程序目录")
	}
	outPath := filepath.Join(filepath.Dir(exe), fmt.Sprintf("主公簿_%d人_%s.xlsx", len(rows), time.Now().Format("20060102_1504")))

	f, err := os.Create(outPath)
	if err != nil {
		return responseError("创建文件失败: " + err.Error())
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	files := []struct {
		name, body string
	}{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRels},
		{"xl/workbook.xml", workbook},
		{"xl/_rels/workbook.xml.rels", workbookRels},
		{"xl/worksheets/sheet1.xml", sheetXML},
	}
	for _, it := range files {
		w, err := zw.Create(it.name)
		if err != nil {
			return responseError("写入失败: " + err.Error())
		}
		if _, err := w.Write([]byte(it.body)); err != nil {
			return responseError("写入失败: " + err.Error())
		}
	}
	if err := zw.Close(); err != nil {
		return responseError("打包失败: " + err.Error())
	}

	return global.Response{
		Message: fmt.Sprintf("已导出 %d 条", len(rows)),
		Data:    outPath,
	}.Success()
}
