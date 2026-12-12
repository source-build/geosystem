package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/joho/godotenv"
)

type databaseFile struct {
	name string
	sql  string
}

func main() {
	dir := flag.String("dir", "", "Explicit directory containing .env, mysql/, and postgresql/")
	resume := flag.Bool("resume-postgres", false, "Skip existing MySQL databases and resume PostgreSQL initialization")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Run from code/: go run ./database/init; or from database/init/: go run .")
		fmt.Fprintln(flag.CommandLine.Output(), "Set MYSQL_HOST, MYSQL_PORT, MYSQL_USER, MYSQL_PASSWORD and PGURL in .env.")
		fmt.Fprintln(flag.CommandLine.Output(), "PGURL='postgresql://geo_admin:your_password@dev-db.example.com:5432/postgres'")
		flag.PrintDefaults()
	}
	flag.Parse()

	start := time.Now()
	log.Print("开始初始化数据库")
	if err := initialize(*dir, *resume); err != nil {
		log.Printf("初始化失败：%v（耗时 %s）", err, time.Since(start).Round(time.Millisecond))
		os.Exit(1)
	}
	log.Printf("全部数据库初始化成功（耗时 %s）", time.Since(start).Round(time.Millisecond))
}

func initialize(dir string, resume bool) error {
	if dir == "" {
		var err error
		dir, err = findInitDir()
		if err != nil {
			return err
		}
	}
	log.Printf("初始化目录：%s", dir)
	mysqlFiles, err := readSQL(filepath.Join(dir, "mysql"))
	if err != nil {
		return err
	}
	postgresFiles, err := readSQL(filepath.Join(dir, "postgresql"))
	if err != nil {
		return err
	}
	log.Printf("已读取 SQL：MySQL %d 份，PostgreSQL %d 份", len(mysqlFiles), len(postgresFiles))
	log.Print("读取并校验 .env 配置")
	env, err := godotenv.Read(filepath.Join(dir, ".env"))
	if err != nil {
		return errors.New("cannot read .env; check the file path and assignment syntax")
	}
	for _, key := range []string{"MYSQL_HOST", "MYSQL_PORT", "MYSQL_USER", "PGURL"} {
		if env[key] == "" {
			return fmt.Errorf("set %s in .env", key)
		}
	}
	port, err := strconv.Atoi(env["MYSQL_PORT"])
	if err != nil || port < 1 || port > 65535 {
		return errors.New("MYSQL_PORT must be between 1 and 65535")
	}

	mysqlConfig := mysql.NewConfig()
	mysqlConfig.Net = "tcp"
	mysqlConfig.Addr = net.JoinHostPort(env["MYSQL_HOST"], env["MYSQL_PORT"])
	mysqlConfig.User = env["MYSQL_USER"]
	mysqlConfig.Passwd = env["MYSQL_PASSWORD"]
	mysqlConfig.Timeout = 10 * time.Second
	mysqlConfig.MultiStatements = true
	mysqlAdmin, err := openMySQL(mysqlConfig)
	if err != nil {
		return err
	}
	defer mysqlAdmin.Close()

	postgresConfig, err := pgx.ParseConfig(env["PGURL"])
	if err != nil {
		return errors.New("PGURL must be a valid PostgreSQL connection string")
	}
	if strings.EqualFold(postgresConfig.Host, "dev-db.example.com") {
		return errors.New("PGURL 仍使用示例地址，请填写 PostgreSQL 的实际连接地址")
	}
	postgresConfig.ConnectTimeout = 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	log.Print("连接 MySQL")
	if err := mysqlAdmin.PingContext(ctx); err != nil {
		return databaseError("连接 MySQL", err)
	}
	log.Print("MySQL 连接成功，连接 PostgreSQL")
	postgresAdmin, err := pgx.ConnectConfig(ctx, postgresConfig)
	if err != nil {
		return databaseError("连接 PostgreSQL", err)
	}
	defer postgresAdmin.Close(context.Background())
	log.Print("PostgreSQL 连接成功，检查所有目标数据库是否已存在")

	for _, file := range mysqlFiles {
		var exists bool
		err := mysqlAdmin.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = ?)", file.name).Scan(&exists)
		if err != nil {
			return databaseError("check MySQL database "+file.name, err)
		}
		if exists != resume {
			if resume {
				return fmt.Errorf("续跑前必须已完成 MySQL 初始化，缺少数据库：%s", file.name)
			}
			return fmt.Errorf("MySQL database already exists: %s", file.name)
		}
	}
	existingPostgres := make(map[string]bool)
	for _, file := range postgresFiles {
		var exists bool
		err := postgresAdmin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", file.name).Scan(&exists)
		if err != nil {
			return databaseError("check PostgreSQL database "+file.name, err)
		}
		if exists && !resume {
			return fmt.Errorf("PostgreSQL database already exists: %s", file.name)
		}
		existingPostgres[file.name] = exists
	}

	log.Print("目标数据库检查通过")
	total := len(mysqlFiles) + len(postgresFiles)
	for i, file := range mysqlFiles {
		if resume {
			log.Printf("[%d/%d] MySQL：跳过已存在的数据库 %s", i+1, total, file.name)
			continue
		}
		log.Printf("[%d/%d] MySQL：创建数据库 %s", i+1, total, file.name)
		if err := initMySQL(ctx, mysqlAdmin, mysqlConfig, file); err != nil {
			return err
		}
		log.Printf("[%d/%d] MySQL：%s 初始化成功", i+1, total, file.name)
	}
	for i, file := range postgresFiles {
		index := len(mysqlFiles) + i + 1
		if existingPostgres[file.name] {
			log.Printf("[%d/%d] PostgreSQL：检查已存在的数据库 %s 是否为空", index, total, file.name)
		} else {
			log.Printf("[%d/%d] PostgreSQL：创建数据库 %s", index, total, file.name)
		}
		if err := initPostgres(ctx, postgresAdmin, postgresConfig, file, existingPostgres[file.name]); err != nil {
			return err
		}
		log.Printf("[%d/%d] PostgreSQL：%s 初始化成功", index, total, file.name)
	}
	return nil
}

func findInitDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		for _, candidate := range []string{dir, filepath.Join(dir, "database", "init")} {
			mysqlDir, mysqlErr := os.Stat(filepath.Join(candidate, "mysql"))
			postgresDir, postgresErr := os.Stat(filepath.Join(candidate, "postgresql"))
			if mysqlErr == nil && postgresErr == nil && mysqlDir.IsDir() && postgresDir.IsDir() {
				return candidate, nil
			}
		}
		if filepath.Dir(dir) == dir {
			return "", errors.New("找不到初始化目录，请使用 -dir 指定包含 mysql 和 postgresql 的目录")
		}
	}
}

func readSQL(dir string) ([]databaseFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	pattern := regexp.MustCompile(`^sourcebuild-geo-[a-z0-9]+(-[a-z0-9]+)*$`)
	var files []databaseFile
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".sql")
		if len(name) > 63 || !pattern.MatchString(name) {
			return nil, fmt.Errorf("invalid target database name: %s", name)
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(string(body)) == "" {
			return nil, fmt.Errorf("empty initialization SQL: %s", entry.Name())
		}
		files = append(files, databaseFile{name: name, sql: string(body)})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no initialization SQL in %s", dir)
	}
	return files, nil
}

func openMySQL(config *mysql.Config) (*sql.DB, error) {
	connector, err := mysql.NewConnector(config)
	if err != nil {
		return nil, databaseError("prepare MySQL connection", err)
	}
	return sql.OpenDB(connector), nil
}

func initMySQL(ctx context.Context, admin *sql.DB, config *mysql.Config, file databaseFile) error {
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+"`"+file.name+"`"+" CHARACTER SET utf8mb4"); err != nil {
		return databaseError("create MySQL database "+file.name, err)
	}
	log.Printf("MySQL：向 %s 导入 SQL", file.name)
	target := config.Clone()
	target.DBName = file.name
	db, err := openMySQL(target)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, file.sql)
	return databaseError("apply MySQL SQL to "+file.name, err)
}

var errPostgresOccupied = errors.New("目标 PostgreSQL 库已有对象，停止续跑")

func initPostgres(ctx context.Context, admin *pgx.Conn, config *pgx.ConnConfig, file databaseFile, exists bool) error {
	if !exists {
		if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{file.name}.Sanitize()); err != nil {
			return databaseError("create PostgreSQL database "+file.name, err)
		}
	}
	target := config.Copy()
	target.Database = file.name
	conn, err := pgx.ConnectConfig(ctx, target)
	if err != nil {
		return databaseError("connect to PostgreSQL database "+file.name, err)
	}
	defer conn.Close(context.Background())
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if exists {
			var occupied bool
			err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname NOT IN ('pg_catalog','information_schema') AND n.nspname NOT LIKE 'pg_%' AND c.relkind IN ('r','p','S','v','m','f'))").Scan(&occupied)
			if err != nil {
				return err
			}
			if occupied {
				return errPostgresOccupied
			}
		}
		log.Printf("PostgreSQL：向 %s 导入 SQL", file.name)
		_, err := tx.Exec(ctx, file.sql, pgx.QueryExecModeSimpleProtocol)
		return err
	})
	if errors.Is(err, errPostgresOccupied) {
		return fmt.Errorf("%s: %w", file.name, err)
	}
	return databaseError("apply PostgreSQL SQL to "+file.name, err)
}

func databaseError(action string, err error) error {
	if err == nil {
		return nil
	}
	var mysqlError *mysql.MySQLError
	var pgError *pgconn.PgError
	var dnsError *net.DNSError
	var connectError *pgconn.ConnectError
	switch {
	case errors.As(err, &mysqlError):
		return fmt.Errorf("%s: MySQL error %d", action, mysqlError.Number)
	case errors.As(err, &pgError):
		return fmt.Errorf("%s: PostgreSQL SQLSTATE %s", action, pgError.Code)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("%s: connection or operation timed out", action)
	case errors.As(err, &dnsError):
		return fmt.Errorf("%s: 无法解析数据库主机，请检查连接地址和 DNS", action)
	case errors.As(err, &connectError):
		return fmt.Errorf("%s: 连接失败，请检查主机、端口、网络和 TLS 配置", action)
	default:
		return fmt.Errorf("%s: %T", action, err)
	}
}
