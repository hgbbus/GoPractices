# How to start a new Go project

For simple programs that have just one file such as `main.go`, you can run the program directly without creating a module. Just navigate to the directory containing your `main.go` file and run:

```bash
go run main.go
```

Otherwise, following the steps below.

Steps:
1. Create a new directory and navigate into it:
    ```bash
    mkdir my-go-project
    cd my-go-project
    ```
2. Initialize a new Go module:
    ```bash
    go mod init my-go-project
    ```
   A `go.mod` file will be created in your project directory.
3. Create a new Go file (e.g., `main.go`) and add your code:
    ```go
    package main

    import "fmt"
    func main() {
         fmt.Println("Hello, World!")
    }
    ```
4. Run your Go program:
    ```bash
    go run .
    ```
   You should see the output: `Hello, World!`
5. To build your Go program into an executable, use:
    ```bash
    go build -o my-go-project
    ```
   This will create an executable file named `my-go-project` in your directory. You can run it with:
    ```bash
    ./my-go-project
    ```
6. To manage dependencies, you can use `go get` to add new packages to your project. For example:
    ```bash
    go get github.com/some/package
    ```
   This will add the package to your `go.mod` file and download it to your project.
7. To tidy up your `go.mod` file and remove any unused dependencies, run:
    ```bash
    go mod tidy
    ```
    This will ensure that your `go.mod` and `go.sum` files are clean and only contain the necessary dependencies for your project.

<br>

**Go module mental model**:
- A go module can be thought of as a container for a set of related Go packages for a **project**.
- A go module (project) is created by running `go mod init <module-name>` in the root directory of your project; `<module-name>` doesn't have to be the same as the root directory name; the result of the command is a `go.mod` file in the root directory of your project.
  - `go.mod` file: This file defines the module's path and its dependencies. It also specifies the Go version used for the module.
- A go module can contain multiple packages; each **must** be in its own subdirectory. Each package can have its own Go files and can be imported by other packages within the same module or by external modules.
- A go module can contain multiple `main` packages, each in its own subdirectory. Each `main` package can be built into a separate executable binary.
  - For example, you can have a `main` package in the root directory of your module, and multiple `main` packages inside their own subdirectories.
  - It is a common practice to have a `cmd` directory in the root of your module, and each subdirectory inside `cmd` contains a `main` package for a separate executable binary. For example:
    ```
    my-go-project/
    ├── cmd/
    │   ├── app1/
    │   │   └── main.go
    │   └── app2/
    │       └── main.go
    ├── pkg/
    │   └── mypackage/
    │       └── mypackage.go
    └── go.mod
    ```