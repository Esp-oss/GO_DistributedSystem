package grades

//init在包被调用时首先运行
func init() {
    students = []Student{
        {
            ID:        1,
            FirstName: "Nick",
            LastName:  "Carter",
            Grades: []Grade{
                {
                    Title: "Quiz 1",
                    Type:  GradeQuiz,
                    Score: 85,
                },
                {
                    Title: "Final Exam",
                    Type:  GradeExam,
                    Score: 94,
                },
                {
                    Title: "Quiz 2",
                    Type:  GradeQuiz,
                    Score: 88,
                },
            },
        },
        {
            ID:        2,
            FirstName: "Maria",
            LastName:  "Garcia",
            Grades: []Grade{
                {
                    Title: "Quiz 1",
                    Type:  GradeQuiz,
                    Score: 92,
                },
                {
                    Title: "Midterm Exam",
                    Type:  GradeExam,
                    Score: 87,
                },
                {
                    Title: "Project",
                    Type:  GradeTest,
                    Score: 95,
                },
            },
        },
    }
}