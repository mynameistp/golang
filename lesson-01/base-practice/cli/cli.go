package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/mynameistp/golang/lesson-01/base-practice/model"
	"github.com/mynameistp/golang/lesson-01/base-practice/service"
)

type Cli struct {
	stv *service.StudentService
	in  *bufio.Reader
	out io.Writer
	esc bool
}

func NewCli(stv *service.StudentService) *Cli {
	return &Cli{
		stv: stv,
		in:  bufio.NewReader(os.Stdin),
		out: os.Stdout,
	}
}

func NewWith(stv *service.StudentService, input io.Reader, out io.Writer) *Cli {
	return &Cli{
		stv: stv,
		in:  bufio.NewReader(input),
		out: out,
	}
}

func (c *Cli) Run() {
	for {
		c.PrintMenu()
		choice := strings.TrimSpace(c.readLine("请选择操作: "))
		if c.esc {
			fmt.Fprintln(c.out, "再见！")
		}

		switch choice {
		case "1":
			c.createStudent()
		case "2":
			c.listStudent()
		case "3":
			c.queryDetail()
		case "4":
			c.UpdateStudent()
		case "5":
			c.deleteStudent()
		case "0":
			fmt.Fprintln(c.out, "再见!")
			return
		default:
			fmt.Fprintf(c.out, "无效的选项: %q，请输入 0-5\n", choice)
		}

	}
}

func (c *Cli) PrintMenu() {
	fmt.Fprint(c.out, `
	===== 学生管理系统 =====
  1. 新增学生
  2. 查看全部学生
  3. 查看学生详情
  4. 修改学生信息
  5. 删除学生
  0. 退出
`)
}

// 打印学生表格信息
func (c *Cli) printStudents(list []model.Student) {
	rows := make([][]string, 0, len(list))

	for _, s := range list {
		rows = append(rows, []string{
			fmt.Sprintf("%d", s.Id),
			s.Name,
			s.Gender,
			fmt.Sprintf("%d", s.Age),
			s.Major,
			fmt.Sprintf("%.1f", s.Score),
			s.Level(),
			s.CreateTime,
		})
	}
	printTable(c.out, []string{"学号", "姓名", "性别", "年龄", "专业", "成绩", "等级", "入学日期"}, rows)

}

// 打印学生详情
func (c *Cli) printDetail(s model.Student) {
	fmt.Fprintf(c.out, "\n学生详情\n")
	fmt.Fprintf(c.out, "  ID:         %d\n", s.Id)
	fmt.Fprintf(c.out, "  姓名:       %s\n", s.Name)
	fmt.Fprintf(c.out, "  性别:       %s\n", s.Gender)
	fmt.Fprintf(c.out, "  年龄:       %d\n", s.Age)
	fmt.Fprintf(c.out, "  专业:       %s\n", s.Major)
	fmt.Fprintf(c.out, "  成绩:       %.1f\n", s.Score)
	fmt.Fprintf(c.out, "  等级:       %s\n", s.Level())
	fmt.Fprintf(c.out, "  入学日期:   %s\n", s.CreateTime)

}

func (c *Cli) readLine(promt string) string {
	fmt.Fprint(c.out, promt)
	line, err := c.in.ReadString('\n')
	if err != nil {
		c.esc = true
	}
	return strings.TrimRight(line, "\r\n")
}

func (c *Cli) readRequired(prompt string) string {
	for {
		v := strings.TrimSpace(c.readLine(prompt))
		if v != "" {
			return v
		}
		if c.esc {
			return ""
		}
		fmt.Fprintln(c.out, "输入不能为空，请重新输入")
	}

}

func (c *Cli) readInt(prompt string) (int, error) {
	for {
		v := strings.TrimSpace(c.readLine(prompt))
		if c.esc {
			return 0, errors.New("输入已结束")
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			fmt.Fprintf(c.out, "  %q 不是合法整数，请重新输入\n", v)
			continue
		}
		return n, nil
	}
}

func (c *Cli) readFloalt(prompt string) (float64, error) {
	for {
		v := strings.TrimSpace(c.readLine(prompt))
		if c.esc {
			return 0, errors.New("输入已结束")
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			fmt.Fprintf(c.out, "%q 不是合法数字，请重新输入\n", v)
			continue
		}
		return f, nil

	}
}

// readWithDefault 读一行，为空时返回默认值。
func (c *Cli) readWithDefault(prompt, def string) string {
	v := strings.TrimSpace(c.readLine(fmt.Sprintf("%s (当前 %s): ", prompt, def)))
	if v == "" {
		return def
	}
	return v
}

// readGenderWithDefault 读性别，为空时返回默认值。
func (c *Cli) readGenderWithDefault(prompt, def string) string {
	v := strings.TrimSpace(c.readLine(fmt.Sprintf("%s (当前 %s): ", prompt, def)))
	switch strings.ToLower(v) {
	case "":
		return def
	case "1", "男", "m", "male":
		return model.GenderMan
	case "2", "女", "f", "female":
		return model.GenderWoman
	}
	fmt.Fprintln(c.out, "  性别输入无效，保留原值")
	return def
}

// readIntWithDefault 读整数，为空时返回默认值。
func (c *Cli) readIntWithDefault(prompt string, def int) int {
	v := strings.TrimSpace(c.readLine(fmt.Sprintf("%s (当前 %d): ", prompt, def)))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		fmt.Fprintf(c.out, "  %q 不是合法整数，保留原值\n", v)
		return def
	}
	return n
}

// readFloatWithDefault 读浮点数，为空时返回默认值。
func (c *Cli) readFloatWithDefault(prompt string, def float64) float64 {
	v := strings.TrimSpace(c.readLine(fmt.Sprintf("%s (当前 %.1f): ", prompt, def)))
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		fmt.Fprintf(c.out, "  %q 不是合法数字，保留原值\n", v)
		return def
	}
	return f
}

// 新增学生
func (c *Cli) createStudent() {
	fmt.Fprintln(c.out, "\n----- 新增学生 -----")
	name := c.readRequired("姓名：")
	gender := c.readRequired("性别 （男/女）")
	age, err := c.readInt("年龄：")
	if err != nil {
		fmt.Fprintln(c.out, " 操作已取消")
	}
	mojor := c.readRequired("专业：")
	score, err := c.readFloalt("成绩 （0-100）:")
	if err != nil {
		fmt.Fprintln(c.out, " 操作已取消")
	}
	student, err := c.stv.Create(*model.NewStudent(name, gender, age, mojor, score))
	if err != nil {
		fmt.Fprintf(c.out, "新增失败: %v\n", err)
	}
	fmt.Fprintf(c.out, "新增成功: %v", student)
}

// 查看全部学生
func (c *Cli) listStudent() {
	list := c.stv.List()
	if len(list) == 0 {
		fmt.Fprintln(c.out, "\n 暂无学生信息")
	}
	fmt.Fprintf(c.out, "\n学生列表（共 %d 人）", len(list))
	c.printStudents(list)4
}

// 查看学生详情
func (c *Cli) queryDetail() {
	fmt.Fprintln(c.out, "\n----学生详情----")
	id, err := c.readInt("学号:")
	if err != nil {
		fmt.Fprintln(c.out, "操作已取消")
	}

	student, err := c.stv.GetById(id)
	if err != nil {
		fmt.Fprintf(c.out, "查询失败: %v\n", err)
		return
	}
	c.printDetail(student)
}

// 修改学生信息
func (c *Cli) UpdateStudent() {
	fmt.Fprintln(c.out, "修改学生信息")
	id, err := c.readInt("学号:")
	if err != nil {
		fmt.Fprintf(c.out, "操作已取消")
		return
	}
	student, err := c.stv.GetById(id)
	if err != nil {
		fmt.Fprintf(c.out, "  查询失败: %v\n", err)
		return
	}
	c.printDetail(student)

	fmt.Fprintln(c.out, "  直接回车表示保留原值")
	name := c.readWithDefault("姓名", student.Name)
	gender := c.readGenderWithDefault("性别 (男/女)", student.Gender)
	age := c.readIntWithDefault("年龄", student.Age)
	major := c.readWithDefault("专业", student.Major)
	score := c.readFloatWithDefault("成绩", student.Score)

	student.Name = name
	student.Gender = gender
	student.Age = age
	student.Major = major
	student.Score = score

	if err := c.stv.Update(student); err != nil {
		fmt.Fprintf(c.out, "修改失败: %v\n", err)
		return
	}
	fmt.Fprintf(c.out, "  修改成功: %v\n", &student)
}

// 删除学生
func (c *Cli) deleteStudent() {
	fmt.Fprintln(c.out, "-----删除学生-----")
	id, err := c.readInt("学号：")
	if err != nil {
		fmt.Fprintf(c.out, "操作已取消")
	}
	student, err := c.stv.GetById(id)
	if err != nil {
		fmt.Fprintf(c.out, "  查询失败: %v\n", err)
		return
	}
	fmt.Fprintf(c.out, "  即将删除: %v\n", &student)
	confirm := strings.ToLower(strings.TrimSpace(c.readLine("确认删除? (y/n): ")))
	if confirm != "y" && confirm != "yes" {
		fmt.Fprintln(c.out, "  已取消")
		return
	}
	if err := c.stv.Delete(id); err != nil {
		fmt.Fprintf(c.out, "删除失败：%v", err)
		return
	}
	fmt.Fprintf(c.out, "删除成功!")
}
