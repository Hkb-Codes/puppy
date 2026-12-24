package puppy

import (
	"fmt"

	"github.com/Hkb-Codes/dog"
)
func Bark()string{
return "woof!"
}

func Barks()string{
return "woof woof woof!"
}

func BigBark()string{
    return dog.WhenGrowsUp(Bark())
}

func BigBarks()string{
    return dog.WhenGrowsUp(Barks())
}

func FromV1(){
    fmt.Println("Hi,I'am from version 1.0.0")
} 

func FromV2(){
    fmt.Println("Hi,I'am from version 2.0.0")
}

func FromV3(){
     fmt.Println("Hi,I'am from version 3 .0.0")
} 