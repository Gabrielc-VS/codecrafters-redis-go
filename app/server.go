package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type ServerConfig struct {
	port   string
	offset uint64

	dir            string
	dbfilename     string
	appendonly     string
	appenddirname  string
	appendfilename string
	appendfsync    string

	master  *MasterConfig
	replica *ReplicaConfig
}

type MasterConfig struct {
	MasterReplID string

	replicaMutex sync.Mutex
	replicas     []*Replica //list of connected replicas to the master
}

type ReplicaConfig struct {
	masterHost string
	masterPort string
}

type Replica struct { //Used to keep track of replica offsets, updated in replconf getack
	conn   net.Conn
	offset uint64
}

var config ServerConfig
var serverRDBFile *RDBFile
var appendFile *os.File
var manifestFile *os.File

// dummy connection for the appendFile
type DiscardConn struct{ net.Conn }

func (DiscardConn) Write(b []byte) (int, error) { return len(b), nil }
func (DiscardConn) Close() error                { return nil }

func createConfig() error {
	//read flags
	port := flag.String("port", "6379", "Port to listen on")
	master := flag.String("replicaof", "", "Master port to listen to")

	wd, err := os.Getwd()
	if err != nil {
		return err
	}

	dir := flag.String("dir", wd, "directory where RDB file stored")
	dbfilename := flag.String("dbfilename", "", "Name of RDB file")
	appendonly := flag.String("appendonly", "no", "Controls whether AOF persistence is enabled or disabled")
	appenddirname := flag.String("appenddirname", "appendonlydir", "The subdirectory under dir where AOF and manifest files are stored")
	appendfilename := flag.String("appendfilename", "appendonly.aof", "The name of the append-only file that records write operations")
	appendfsync := flag.String("appendfsync", "everysec", "How often buffered writes are flushed to the AOF file on disk")

	flag.Parse()

	if *appendonly != "no" && *appendonly != "yes" {
		return fmt.Errorf("Invalid value for appendonly flag, must be yes or no")
	}

	config = ServerConfig{
		port:   *port,
		offset: 0,

		dir:            *dir,
		dbfilename:     *dbfilename,
		appendonly:     *appendonly,
		appenddirname:  *appenddirname,
		appendfilename: *appendfilename,
		appendfsync:    *appendfsync,
	}

	//every server has a port and offset
	// offset is no. bytes of commands the server has reader
	// 	this is updated in handle connection after a valid command is read

	serverRDBFile, err = parseRDB(filepath.Join(config.dir, config.dbfilename))
	if err != nil {
		return err
	}

	if *appendonly == "yes" {
		err := GetAppendFile(appenddirname, appendfilename, appendfsync)
		if err != nil {
			return err
		}
	}
	//if we were send the replicaof flag
	if *master != "" {
		//get the master host and port from the flag
		masterHost, masterPort, ok := strings.Cut(*master, " ")
		if !ok {
			return fmt.Errorf("Invalid master server, must be masterHost masterPort")
		}

		//attempt to bind to master
		conn, err := net.Dial("tcp", net.JoinHostPort(masterHost, masterPort))
		if err != nil {
			fmt.Println("Failed to bind to master")
			os.Exit(1)
		}

		//send configuration commands and receive the reader established on connection
		//	receive reader in case any commands left in reader
		reader, err := configureReplica(conn)
		if err != nil {
			fmt.Println("Replica error:", err.Error())
			os.Exit(1)
		}

		//set config
		config.master = nil
		config.replica = &ReplicaConfig{
			masterHost: masterHost,
			masterPort: masterPort,
		}

		//create connection for master propagation
		go handleConnection(conn, reader, true)

	} else { //otherwise we assume its a master server so give it a random id
		config.master = &MasterConfig{
			MasterReplID: generateRandomHex(40),
		}
		config.replica = nil
	}

	return nil
}

func replayAppendFile(appendDir string) error {
	getFile := func(pattern string) (*os.File, error) {
		files, err := filepath.Glob(pattern)
		if err != nil {
			return nil, err
		}
		if len(files) != 1 {
			fmt.Println("no. files: ", len(files))
			return nil, fmt.Errorf("Invalid no. files")
		}
		fmt.Println("Get file: ", files[0])
		file, err := os.Open(files[0])
		if err != nil {
			return nil, err
		}

		return file, nil
	}

	var err error
	manifestFile, err = getFile(appendDir + "/*.manifest")
	if err != nil {
		return err
	}

	//find the append file name with type i
	manifestReader := bufio.NewReader(manifestFile)

	for {
		line, err := manifestReader.ReadString('\n')
		if err != nil { //always return error, we reply on the type = i check to break out of loop
			return err
		}

		var fileName string
		var fileSeq int
		var fileType rune

		fmt.Sscanf(line, "file %s seq %d type %c", &fileName, &fileSeq, &fileType)
		if fileType == 'i' {
			config.appendfilename = fileName[:strings.Index(fileName, ".")]

			appendFile, err = getFile(appendDir + "/*" + fileName)
			if err != nil {
				return err
			}
			break
		}
	}

	//create connection to send the append file commands
	handleConnection(DiscardConn{}, bufio.NewReader(appendFile), false)

	return nil
}
func createAppendManifest(appendDir string) error {
	fmt.Println("appendDir: ", appendDir)
	if err := os.MkdirAll(appendDir, 0755); err != nil { //create dir
		return err
	}
	appendFileName := fmt.Sprintf("%s.1.incr.aof", config.appendfilename)

	var err error
	fmt.Println("appendFile: ", filepath.Join(appendDir, appendFileName))
	appendFile, err = os.Create(filepath.Join(appendDir, appendFileName))
	if err != nil {
		return err
	}

	fmt.Println("manifestFile: ", filepath.Join(appendDir, config.appendfilename+".manifest"))
	manifestFile, err = os.Create(filepath.Join(appendDir, config.appendfilename+".manifest"))
	if err != nil {
		return err
	}

	if _, err := manifestFile.Write([]byte(fmt.Sprintf("file %s seq %d type %c", appendFileName, 1, 'i'))); err != nil {
		return err
	}

	return nil
}

func GetAppendFile(appenddirname, appendfilename, appendfsync *string) error {
	//check if the directory already exists
	appendDir := filepath.Join(config.dir, *appenddirname)
	info, err := os.Stat(appendDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) { //if already exists but was an error
		return err
	}

	//so either exists or doesn't, now check
	if err != nil { // this means it does not exist, so create
		fmt.Println("Create manifest")
		if err := createAppendManifest(appendDir); err != nil {
			return err
		}
	}

	if info.IsDir() {
		if err := replayAppendFile(appendDir); err != nil {
			return err
		}
	} else {
		return fmt.Errorf("Invalid object exists at append directory")
	}

	return nil
}

func configureReplica(conn net.Conn) (*bufio.Reader, error) {
	//reader for the new established connection between master and replica
	reader := bufio.NewReader(conn)

	//function to send a command and ensure we get an expected response
	sendCommand := func(args []any, expectedResponse string) error {
		if _, err := conn.Write([]byte(EncodeRESParray(args))); err != nil {
			return err
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		if !strings.HasPrefix(line, expectedResponse) {
			return fmt.Errorf("Unexpected response")
		}

		return nil
	}

	//replica connection commands
	if err := sendCommand([]any{"PING"}, "+PONG"); err != nil {
		return nil, err
	}
	if err := sendCommand([]any{"REPLCONF", "listening-port", config.port}, "+OK"); err != nil {
		return nil, err
	}
	if err := sendCommand([]any{"REPLCONF", "capa", "psync2"}, "+OK"); err != nil {
		return nil, err
	}
	if err := sendCommand([]any{"PSYNC", "?", "-1"}, "+FULLRESYNC"); err != nil {
		return nil, err
	}

	//this handles the reading of the RDB file
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	if line[0] != '$' {
		return nil, fmt.Errorf("Invalid prefix")
	}

	//get length of the file
	length, err := strconv.Atoi(strings.TrimSpace(line[1:]))

	//copies exactly n bytes from reader and then discards
	//we discard as the parser will return an error when reading
	//this ensures that if we have extra bytes the parser throws error
	//	or if we have less bytes than the length the copy throws and error
	if _, err := io.CopyN(io.Discard, reader, int64(length)); err != nil {
		return nil, err
	}

	//need to return reader as it might keep a command sent after connection
	return reader, nil
}

func addReplica(conn net.Conn) {
	if config.master == nil { //should never be called before we check this, but in case
		return
	}

	//then we add the replica
	// give replica masters offset to ensure no mismatch between replica added after already running master
	config.master.replicaMutex.Lock()
	config.master.replicas = append(config.master.replicas, &Replica{conn, config.offset})
	config.master.replicaMutex.Unlock()
}

func configGet(args []string) string {
	if len(args) != 3 {
		return ErrNumArgs
	}
	if args[1] != "GET" {
		return ErrArgFormat
	}

	switch args[2] {
	case "dir":
		return EncodeRESParray([]any{"dir", config.dir})
	case "dbfilename":
		return EncodeRESParray([]any{"dbfilename", config.dbfilename})
	case "appendonly":
		return EncodeRESParray([]any{"appendonly", config.appendonly})
	case "appenddirname":
		return EncodeRESParray([]any{"appenddirname", config.appenddirname})
	case "appendfilename":
		return EncodeRESParray([]any{"appendfilename", config.appendfilename})
	case "appendfsync":
		return EncodeRESParray([]any{"appendfsync", config.appendfsync})
	}

	return ErrArgFormat
}
