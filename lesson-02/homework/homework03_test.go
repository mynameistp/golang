package homework

import (
	"testing"

	"github.com/mynameistp/golang/lesson-02/testutil"
)

func TestHomeWorkBlog(t *testing.T) {
	db := testutil.NewTestDB(t, "blog.db")

	if err := db.AutoMigrate(&User{}, &Post{}, &Comment{}); err != nil {
		t.Fatalf("failed to create table: %v \n", err)
	}

	// 删除"blog.db"库中表里面所有内容
	// db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&User{})
	// db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&Post{})
	// db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&Comment{})

	// 创建用户、文章、评论：预期结果：对应数据是否创建、创建时钩子函数是否生效
	// t.Run("blog/create/user", func(t *testing.T) {
	// 	user := User{
	// 		Name: "谭攀",
	// 		Age:  18,
	// 		Posts: []Post{
	// 			{
	// 				Content: "稀里糊涂一大堆文字，你想看你也看不懂，你不懂，我不懂，大家一起嘻嘻哈哈，世界快乐又多彩！",
	// 				Title:   "让世界更美好",
	// 				Comments: []Comment{
	// 					Comment{
	// 						Content: "这篇文章真好",
	// 						Love:    true,
	// 						Support: true,
	// 					},
	// 				},
	// 			},
	// 		},
	// 	}

	// 	// 嵌套关联会一次性写入 users / posts / comments 三张表，
	// 	// 外键由 GORM 自动回填，不需要手动指定 UserID / PostID

	// 	if err := db.Create(&user).Error; err != nil {
	// 		t.Fatalf("failed to create user : %v", user)
	// 	}

	// 	for i := range user.Posts {
	// 		for j := range user.Posts[i].Comments {
	// 			user.Posts[i].Comments[j].UserID = user.ID
	// 		}
	// 	}
	// 	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Save(&user).Error; err != nil {
	// 		t.Fatalf("user=%d posts=%d comments=%d", user.ID, len(user.Posts), len(user.Posts[0].Comments))
	// 	}

	// })

	// // 查询某个用户发布的所有文章及其对应的评论信息。
	// t.Run("blog/queryAllPost", func(t *testing.T) {

	// 	userID := 1
	// 	result := User{}

	// 	// Model 需要传结构体指针来指明表；只按主键查时直接把 ID 作为 First 的第二个参数
	// 	// clause.Associations 加载一层关联(Posts)，"Posts.Comments" 显式加载嵌套的评论
	// 	if err := db.Preload(clause.Associations).Preload("Posts.Comments").First(&result, userID).Error; err != nil {
	// 		t.Fatalf("failed to query user: %v", err)
	// 	}

	// 	t.Logf("结果信息：%v", result)
	// 	for _, post := range result.Posts {
	// 		t.Logf("  post[%d] %q comments=%d", post.ID, post.Title, len(post.Comments))
	// 		for _, c := range post.Comments {
	// 			t.Logf("    comment[%d] %q love=%v", c.ID, c.Content, c.Love)
	// 		}
	// 	}
	// })

	// // 编写Go代码，使用Gorm查询评论数量最多的文章信息
	// t.Run("blog/queryMaxCommentPost", func(t *testing.T) {
	// 	type PostWithCommentCount struct {
	// 		Post
	// 		MaxCount int
	// 	}

	// 	result := PostWithCommentCount{}

	// 	if err := db.Model(&Post{}).
	// 		Select("posts.*,count(comments.id) as max_comment").
	// 		Joins("left join comments on comments.post_id = posts.id").
	// 		Group("posts.id").Order("max_comment desc").Limit(1).Scan(&result).Error; err != nil {
	// 		t.Fatalf("failed to query user: %v", err)
	// 	}
	// 	t.Fatalf("result: %v", result)
	// })

	// 删除评论，验证钩子函数是否执行成功
	t.Run("blog/delete", func(t *testing.T) {
		userId := 6

		if err := db.Where("user_Id = ?", userId).Delete(&Comment{}).Error; err != nil {
			t.Fatalf("failed to delete comment")
		}

	})

}
