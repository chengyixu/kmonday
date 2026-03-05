package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/minervacap2022/klik-monday-cli/internal/api"
	"github.com/minervacap2022/klik-monday-cli/internal/auth"
	"github.com/minervacap2022/klik-monday-cli/internal/output"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "kmonday",
	Short: "Monday.com CLI for KLIK platform",
	Long:  "Command-line interface for Monday.com GraphQL API. Auth via MONDAY_API_TOKEN env var.",
}

func getClient() *api.Client {
	token, err := auth.GetToken()
	if err != nil {
		output.Error(err.Error())
		os.Exit(1)
	}
	return api.NewClient(token)
}

// --- board commands ---

var boardCmd = &cobra.Command{
	Use:   "board",
	Short: "Manage boards",
}

var boardListCmd = &cobra.Command{
	Use:   "list",
	Short: "List boards",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := getClient()
		limit, _ := cmd.Flags().GetInt("limit")

		query := fmt.Sprintf(`{ boards(limit: %d) { id name state board_kind } }`, limit)
		result, err := client.Query(query, nil)
		if err != nil {
			return err
		}
		output.RawJSON(result)
		return nil
	},
}

var boardGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get board details",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := getClient()
		id, _ := cmd.Flags().GetString("id")

		query := fmt.Sprintf(`{ boards(ids: [%s]) { id name state board_kind columns { id title type } groups { id title } } }`, id)
		result, err := client.Query(query, nil)
		if err != nil {
			return err
		}
		output.RawJSON(result)
		return nil
	},
}

// --- item commands ---

var itemCmd = &cobra.Command{
	Use:   "item",
	Short: "Manage items",
}

var itemListCmd = &cobra.Command{
	Use:   "list",
	Short: "List items on a board",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := getClient()
		boardID, _ := cmd.Flags().GetString("board")
		limit, _ := cmd.Flags().GetInt("limit")

		query := fmt.Sprintf(`{ boards(ids: [%s]) { items_page(limit: %d) { items { id name state column_values { id text value } } } } }`, boardID, limit)
		result, err := client.Query(query, nil)
		if err != nil {
			return err
		}
		output.RawJSON(result)
		return nil
	},
}

var itemCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an item",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := getClient()
		boardID, _ := cmd.Flags().GetString("board")
		groupID, _ := cmd.Flags().GetString("group")
		name, _ := cmd.Flags().GetString("name")

		boardIDInt, _ := strconv.ParseInt(boardID, 10, 64)
		vars := map[string]interface{}{
			"boardId": boardIDInt,
			"groupId": groupID,
			"name":    name,
		}

		query := `mutation($boardId: ID!, $groupId: String!, $name: String!) {
			create_item(board_id: $boardId, group_id: $groupId, item_name: $name) {
				id name state
			}
		}`
		result, err := client.Query(query, vars)
		if err != nil {
			return err
		}
		output.RawJSON(result)
		return nil
	},
}

var itemUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an item column value",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := getClient()
		boardID, _ := cmd.Flags().GetString("board")
		itemID, _ := cmd.Flags().GetString("id")
		column, _ := cmd.Flags().GetString("column")
		value, _ := cmd.Flags().GetString("value")

		boardIDInt, _ := strconv.ParseInt(boardID, 10, 64)
		itemIDInt, _ := strconv.ParseInt(itemID, 10, 64)
		vars := map[string]interface{}{
			"boardId":  boardIDInt,
			"itemId":   itemIDInt,
			"columnId": column,
			"value":    value,
		}

		query := `mutation($boardId: ID!, $itemId: ID!, $columnId: String!, $value: JSON!) {
			change_simple_column_value(board_id: $boardId, item_id: $itemId, column_id: $columnId, value: $value) {
				id name
			}
		}`
		result, err := client.Query(query, vars)
		if err != nil {
			return err
		}
		output.RawJSON(result)
		return nil
	},
}

// --- group commands ---

var groupCmd = &cobra.Command{
	Use:   "group",
	Short: "Manage groups",
}

var groupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List groups on a board",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := getClient()
		boardID, _ := cmd.Flags().GetString("board")

		query := fmt.Sprintf(`{ boards(ids: [%s]) { groups { id title color archived deleted } } }`, boardID)
		result, err := client.Query(query, nil)
		if err != nil {
			return err
		}
		output.RawJSON(result)
		return nil
	},
}

// --- column commands ---

var columnCmd = &cobra.Command{
	Use:   "column",
	Short: "Manage columns",
}

var columnListCmd = &cobra.Command{
	Use:   "list",
	Short: "List columns on a board",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := getClient()
		boardID, _ := cmd.Flags().GetString("board")

		query := fmt.Sprintf(`{ boards(ids: [%s]) { columns { id title type settings_str } } }`, boardID)
		result, err := client.Query(query, nil)
		if err != nil {
			return err
		}
		output.RawJSON(result)
		return nil
	},
}

func init() {
	// board
	boardListCmd.Flags().Int("limit", 25, "Max boards")
	boardGetCmd.Flags().String("id", "", "Board ID")
	boardGetCmd.MarkFlagRequired("id")
	boardCmd.AddCommand(boardListCmd, boardGetCmd)

	// item
	itemListCmd.Flags().String("board", "", "Board ID")
	itemListCmd.Flags().Int("limit", 25, "Max items")
	itemListCmd.MarkFlagRequired("board")

	itemCreateCmd.Flags().String("board", "", "Board ID")
	itemCreateCmd.Flags().String("group", "", "Group ID")
	itemCreateCmd.Flags().String("name", "", "Item name")
	itemCreateCmd.MarkFlagRequired("board")
	itemCreateCmd.MarkFlagRequired("group")
	itemCreateCmd.MarkFlagRequired("name")

	itemUpdateCmd.Flags().String("board", "", "Board ID")
	itemUpdateCmd.Flags().String("id", "", "Item ID")
	itemUpdateCmd.Flags().String("column", "", "Column ID")
	itemUpdateCmd.Flags().String("value", "", "New value (JSON string)")
	itemUpdateCmd.MarkFlagRequired("board")
	itemUpdateCmd.MarkFlagRequired("id")
	itemUpdateCmd.MarkFlagRequired("column")
	itemUpdateCmd.MarkFlagRequired("value")

	itemCmd.AddCommand(itemListCmd, itemCreateCmd, itemUpdateCmd)

	// group
	groupListCmd.Flags().String("board", "", "Board ID")
	groupListCmd.MarkFlagRequired("board")
	groupCmd.AddCommand(groupListCmd)

	// column
	columnListCmd.Flags().String("board", "", "Board ID")
	columnListCmd.MarkFlagRequired("board")
	columnCmd.AddCommand(columnListCmd)

	rootCmd.AddCommand(boardCmd, itemCmd, groupCmd, columnCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
