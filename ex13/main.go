package main

func main() {
	type Student struct {
		FirstName string
		LastName  string
	}
	type Class struct {
		ClassName string
		Student
	}

	var stud1 Student = Student{
		FirstName: "Josef",
		LastName:  "Berghain",
	}
	var stud2 Student = Student{
		FirstName: "Nick",
		LastName:  "Folter",
	}
	var stud3 Student = Student{
		FirstName: "Urunigamania",
		LastName:  "Estermann",
	}
	var stud4 Student = Student{
		FirstName: "Angela",
		LastName:  "Merkel",
	}
	var stud5 Student = Student{
		FirstName: "Simmoneta",
		LastName:  "Sommaruga",
	}

	var class1 Class = Class{
		ClassName: "A1",
		Student:   stud1,
	}

	var class2 Class = Class{
		ClassName: "B2",
		Student:   stud5,
	}

	teachingModules := map[string]uint{
		"Module1": 122,
		"Module2": 133,
		"Module3": 199,
	}

}
