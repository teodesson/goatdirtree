# Directory Listing Tree

A small Go command-line utility that converts a standard Windows `dir /s` text listing into a readable, alphabetized tree. Directories are listed before files, and file sizes and `dir` summary lines are omitted.

## Create an input listing

In Command Prompt, run `dir /s` on the drive or directory you want to list. For the external drive used to create the supplied sample input:

```cmd
dir E:\ /s > C:\Projects\Temp\filelist.txt
```

Save the listing outside the drive being scanned so it does not appear in its own listing. Replace `E:\` and the output path as needed.

## Run

From this project directory:

```cmd
go run . -i C:\Projects\Temp\filelist.txt -o C:\Projects\Temp\tree.txt
```

The required options are:

- `-i <input file>`: text file created by `dir /s`
- `-o <output file>`: path to write the tree (an existing file is overwritten)

To build an executable first:

```cmd
go build -o goatdirtree.exe .
goatdirtree.exe -i filelist.txt -o tree.txt
```
