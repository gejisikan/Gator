package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/gejisikan/Gator/internal/command"
	"github.com/gejisikan/Gator/internal/config"
	"github.com/gejisikan/Gator/internal/database"
	"github.com/gejisikan/Gator/internal/rss"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

const LOGIN = "login"
const REGISTER = "register"
const USERS = "users"
const RESET = "reset"
const AGG = "agg"
const ADDFEED = "addfeed"
const FEEDS = "feeds"
const FOLLOW = "follow"
const FOLLOWING = "following"
const UNFOLLOW = "unfollow"

var ctx context.Context
var cfg config.Config
var dbStateValue *dbState

const url = "https://www.wagslane.dev/index.xml"

type dbState struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	var err error
	cfg, err = config.Read()
	if err != nil {
		fmt.Printf("config get err %v\n", err)
		os.Exit(1)
	}
	dbStateValue = new(dbState)
	err = Opensql(dbStateValue, cfg)
	if err != nil {
		fmt.Printf("database err %v\n", err)
		os.Exit(1)
	}
	ctx = context.Background()

	cmdState := new(command.State)
	cmdState.Config = &cfg

	cmds := command.NewCommands()
	cmds.Register(LOGIN, HandlerLogin)
	cmds.Register(REGISTER, HandlerRegister)
	cmds.Register(RESET, HandlerReset)
	cmds.Register(USERS, HandlerUsers)
	cmds.Register(AGG, HandlerAgg)
	cmds.Register(ADDFEED, HandlerAddfeed)
	cmds.Register(FEEDS, HandlerFeed)
	cmds.Register(FOLLOW, HandlerFollow)
	cmds.Register(FOLLOWING, HandlerFollowing)
	cmds.Register(UNFOLLOW, HandlerUnFollow)

	arg := os.Args[1:]

	cmd := new(command.Command)
	cmd.Name = arg[0]
	cmd.Arguments = arg
	err = cmds.Run(cmdState, *cmd)

	if err != nil {
		fmt.Printf("run err %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)

}

func fileCreate(cfg config.Config) error {
	path, err := config.GetConfigFilePath()
	if err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer file.Close()

	encoder := json.NewEncoder(file)

	encoder.SetIndent("", "  ")

	if err := encoder.Encode(cfg); err != nil {
		return err
	}
	return nil
}

func hasUser(context context.Context, userName string, dbState dbState) (bool, error) {
	_, err := dbState.db.GetUser(context, userName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return true, err
	}
	return true, nil
}

func RegisterQueriesStart(context context.Context, userName string, dbState dbState) error {
	ok, err := hasUser(context, userName, dbState)
	if err != nil {
		return err
	}
	if ok {
		return fmt.Errorf("Error: This user already exists.")
	}
	now := time.Now()
	createUserParams := new(database.CreateUserParams)
	createUserParams.ID = uuid.New()
	createUserParams.UpdatedAt = now
	createUserParams.CreatedAt = now
	createUserParams.Name = userName
	user, err := dbState.db.CreateUser(context, *createUserParams)
	if err != nil {
		return err
	}
	fmt.Printf("set user is %s\n", user.Name)
	return nil
}

func resetUsers(context context.Context, dbState dbState) error {
	err := dbState.db.ResetUsers(context)
	if err != nil {
		return err
	}
	return nil
}

func getUserName(context context.Context, dbState dbState) ([]string, error) {
	nameList, err := dbState.db.GetUserName(context)
	if err != nil {
		return nil, err
	}
	return nameList, nil
}

func getFeeds(context context.Context, dbState dbState) ([]database.GetFeedsRow, error) {
	feedsList, err := dbState.db.GetFeeds(context)
	if err != nil {
		return nil, err
	}
	return feedsList, nil
}

func createFeedFollow(context context.Context, dbState dbState, user_id, feed_id uuid.UUID) (database.CreateFeedFollowRow, error) {
	now := time.Now()
	createFeedFollowParams := new(database.CreateFeedFollowParams)
	createFeedFollowParams.ID = uuid.New()
	createFeedFollowParams.UpdatedAt = now
	createFeedFollowParams.CreatedAt = now
	createFeedFollowParams.UserID = user_id
	createFeedFollowParams.FeedID = feed_id
	feedsList, err := dbState.db.CreateFeedFollow(context, *createFeedFollowParams)
	if err != nil {
		return feedsList, err
	}
	return feedsList, nil
}

func getCurrentUserId(context context.Context, dbState dbState, userName string) (uuid.UUID, error) {
	userId, err := dbState.db.GetCurrentUserId(context, userName)
	if err != nil {
		return uuid.Nil, err
	}
	return userId, nil
}

func getGetFeedsId(context context.Context, dbState dbState, url string) (uuid.UUID, error) {
	feedsId, err := dbState.db.GetFeedsUrlForUrl(context, url)
	if err != nil {
		return uuid.Nil, err
	}
	return feedsId, nil
}

func getFollows(context context.Context, dbState dbState, userName string) ([]database.GetFeedFollowsForUserRow, error) {
	followNameList, err := dbState.db.GetFeedFollowsForUser(context, userName)
	if err != nil {
		return followNameList, err
	}
	return followNameList, nil
}

func DeleteFollows(context context.Context, dbState dbState, user_id, feed_id uuid.UUID) error {
	unfollowParams := new(database.UnfollowParams)
	unfollowParams.UserID = user_id
	unfollowParams.FeedID = feed_id
	err := dbState.db.Unfollow(context, *unfollowParams)
	if err != nil {
		return err
	}
	return nil
}

func setfeeds(context context.Context, dbState dbState, feedName string, feedUrl string, currentUserId uuid.UUID) error {
	now := time.Now()
	createFeedsParams := new(database.CreateFeedsParams)
	createFeedsParams.ID = uuid.New()
	createFeedsParams.UpdatedAt = now
	createFeedsParams.CreatedAt = now
	createFeedsParams.Name = feedName
	createFeedsParams.Url = feedUrl
	createFeedsParams.UserID = currentUserId
	user, err := dbState.db.CreateFeeds(context, *createFeedsParams)
	if err != nil {
		return err
	}
	fmt.Printf("set user is %s\n", user.Name)
	return nil
}

func Opensql(dbState *dbState, cfg config.Config) error {
	db, err := sql.Open("postgres", cfg.Connection_string)
	if err != nil {
		return err
	}
	dbState.db = database.New(db)
	return nil
}

func HandlerLogin(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) < 2 {
		return fmt.Errorf("command argument is null")
	}
	s.Config.Current_user_name = cmd.Arguments[1]
	ok, err := hasUser(ctx, cmd.Arguments[1], *dbStateValue)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	if ok {
		err = fileCreate(cfg)
		if err != nil {
			return fmt.Errorf("file create err %v\n", err)
		}
		fmt.Println("user has been set")
		return nil

	}
	return fmt.Errorf("The user does not exist.\n")

}

func HandlerRegister(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) < 2 {
		return fmt.Errorf("command argument is null")
	}
	s.Config.Current_user_name = cmd.Arguments[1]
	err := RegisterQueriesStart(ctx, cmd.Arguments[1], *dbStateValue)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	err = fileCreate(cfg)
	if err != nil {
		return fmt.Errorf("file create err %v\n", err)
	}
	fmt.Println("user has been register")
	return nil
}

func HandlerReset(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("command argument is not null")
	}
	err := resetUsers(ctx, *dbStateValue)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}

	fmt.Printf("reset ok\n")
	return nil
}

func HandlerUsers(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("command argument is not null")
	}
	userNameList, err := getUserName(ctx, *dbStateValue)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	for _, userName := range userNameList {
		if userName == s.Config.Current_user_name {
			fmt.Printf("%s (current)\n", userName)
		} else {
			fmt.Printf("%s \n", userName)
		}

	}
	return nil
}

func HandlerAgg(_ *command.State, cmd command.Command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("command argument is not null")
	}
	reeReslut, err := rss.FetchFeed(ctx, url)
	if err != nil {
		return fmt.Errorf("WEB err %v\n", err)
	}
	fmt.Println(reeReslut)
	return nil
}

func HandlerAddfeed(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) < 3 {
		return fmt.Errorf("command argument is not enough")
	}
	currentUserId, err := getCurrentUserId(ctx, *dbStateValue, s.Config.Current_user_name)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}

	err = setfeeds(ctx, *dbStateValue, cmd.Arguments[1], cmd.Arguments[2], currentUserId)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}

	feedsId, err := getGetFeedsId(ctx, *dbStateValue, cmd.Arguments[2])
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}

	feedsList, err := createFeedFollow(ctx, *dbStateValue, currentUserId, feedsId)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}

	fmt.Printf("follow user: %s\n", feedsList.UserName)
	fmt.Printf("follow feeds: %s\n", feedsList.FeedName)
	return nil
}

func HandlerFeed(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("command argument is null")
	}
	feedsList, err := getFeeds(ctx, *dbStateValue)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	for _, feeds := range feedsList {
		fmt.Printf("feeds name：%s\n", feeds.Name)
		fmt.Printf("feeds url：	%s\n", feeds.Url)
		fmt.Printf("feeds user name：%s\n", feeds.Name_2.String)
	}
	return nil
}

func HandlerFollow(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) != 2 {
		return fmt.Errorf("command argument is not enough")
	}

	currentUserId, err := getCurrentUserId(ctx, *dbStateValue, s.Config.Current_user_name)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}

	feedsId, err := getGetFeedsId(ctx, *dbStateValue, cmd.Arguments[1])
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	feedsList, err := createFeedFollow(ctx, *dbStateValue, currentUserId, feedsId)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	fmt.Printf("follow user: %s\n", feedsList.UserName)
	fmt.Printf("follow feeds: %s\n", feedsList.FeedName)
	return nil
}

func HandlerFollowing(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("command argument is null")
	}

	followNameList, err := getFollows(ctx, *dbStateValue, s.Config.Current_user_name)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	for _, v := range followNameList {
		fmt.Printf("follow user name:%s, follow feeds name:%s", v.UserName, v.FeedName)
	}
	return nil
}

func HandlerUnFollow(s *command.State, cmd command.Command) error {
	if len(cmd.Arguments) != 2 {
		return fmt.Errorf("command argument is not enough")
	}

	currentUserId, err := getCurrentUserId(ctx, *dbStateValue, s.Config.Current_user_name)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}

	feedsId, err := getGetFeedsId(ctx, *dbStateValue, cmd.Arguments[1])
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	err = DeleteFollows(ctx, *dbStateValue, currentUserId, feedsId)
	if err != nil {
		return fmt.Errorf("database err %v\n", err)
	}
	fmt.Printf("follow user: %s is delete ok\n", s.Config.Current_user_name)
	return nil
}
