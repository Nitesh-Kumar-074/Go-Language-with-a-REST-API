package main

import (
	// "bufio"
	// "fmt"
	// "os"
)

func main() {
	
	/*f, err := os.Open("example.txt")
	if err != nil{
		//log the error
		panic(err)
	}

	fileInfo, err := f.Stat()
	if err != nil{
		//log the error
		panic(err)
	}

	fmt.Println("file name",fileInfo.Name())
	fmt.Println("file size",fileInfo.Size())
	fmt.Println("file or folder",fileInfo.IsDir())
	fmt.Println("file permissions",fileInfo.Mode())
	fmt.Println("file modified at",fileInfo.ModTime())

	*/

	//Read content of field
	// fmt.Println("----Reading content of file-----")

	// f,err := os.Open("C:/Users/DELL/Desktop/Java Advanced/Go Language/25_files/example.txt")
	// //If you use the relative path in the file make sure that you are present in the same directory of that path
	// if err != nil{
	// 	panic(err)
	// }

	// defer f.Close()

	// buf := make([]byte,12)

	// d, err := f.Read(buf)

	// if err != nil{
	// 	panic(err)
	// }

	// for i := 0;i<len(buf);i++{
	// println("data", d," ",string(buf[i]))
	// }

	// //Alternatively

	// data,err := os.ReadFile("C:/Users/DELL/Desktop/Java Advanced/Go Language/25_files/example.txt")

	// if err != nil{
	// 	panic(err)
	// }
	// fmt.Println("Content of file :- ",string(data))
	// //If file is large than it will create problem





	//read folders

	// dir,err := os.Open("../")

	// if err != nil{
	// 	panic(err)
	// }
	// defer dir.Close()

	// fileInfo,err := dir.ReadDir(-1) //parameter n<=0 -> all files else n > 0 -> return n entries

	// for _,fi := range fileInfo{
	// 	fmt.Println(fi.Name(),fi.IsDir())
	// }




	//create a file

	// f,err := os.Create("C:/Users/DELL/Desktop/Java Advanced/Go Language/25_files/example2.txt")

	// if err != nil{
	// 	panic(err)
	// }

	// defer f.Close()

	// // f.WriteString("Hi Go")
	// // f.WriteString(" Nice language") // It will append

	// bytes := []byte("Hello Golang") //It will override
	// f.Write(bytes)






	//read and write to another file (streaming fashion)

	/*sourceFile,err := os.Open("C:/Users/DELL/Desktop/Java Advanced/Go Language/25_files/example.txt")

	if err != nil {
		panic(err)
	}

	defer sourceFile.Close()

	destFile,err := os.Create("C:/Users/DELL/Desktop/Java Advanced/Go Language/25_files/example2.txt")

	if err != nil{
		panic(err)
	}

	defer destFile.Close()

	reader := bufio.NewReader(sourceFile) // default size :- 4096
	writer := bufio.NewWriter(destFile)

	for{
		b,err := reader.ReadByte()
		if err != nil{
			if err.Error() != "EOF"{
			panic(err)
			} else{
				break
			}
		}
		err2 := writer.WriteByte(b)
		if err2 != nil{
			panic(err2)
		}
	}


	writer.Flush()

	fmt.Println("Written to new file succesfully")
	*/


	//delete a file
	
	/*
	
	err := os.Remove("c:/Users/DELL/Desktop/Java Advanced/Go Language/25_files/example2.txt")

	if err != nil{
		panic(err)
	}

	fmt.Println("File deleted successfully")

	*/
}