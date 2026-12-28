package builder

import (
	"bufio"
	"context"
	"os"
	"strings"

	"github.com/rafaeldepontes/gini/internal/log"
	enums "github.com/rafaeldepontes/gini/internal/project/builder/enums/database"
)

// databaseFlow handles the logic behind the docker-compose and the dockerfile, it appears only once at the start.
func databaseFlow(ctx context.Context, app Application) error {
	want, err := hasDatabase(ctx, app.Log)
	if err != nil {
		return err
	}

	if want {
		choices, err := askDatabase(app.Log)
		if err != nil {
			return err
		}

		for _, choice := range choices {
			switch strings.TrimSpace(choice) {
			case enums.Postgres:
				if err := createCompose(app, "postgres"); err != nil {
					return err
				}

			case enums.MySql:
				if err := createCompose(app, "mysql"); err != nil {
					return err
				}

			case enums.SqlServer:
				if err := createCompose(app, "sqlserver"); err != nil {
					return err
				}

			case enums.Mongo:
				if err := createCompose(app, "mongo"); err != nil {
					return err
				}

			case enums.Redis:
				if err := createGenericCompose(app, "redis-compose"); err != nil {
					return err
				}

			default:
				app.Log.Warningln("Invalid input, using PostgreSQL as the default...")
				if err := createCompose(app, "postgres"); err != nil {
					return err
				}

			}
		}
	}
	return nil
}

func askDatabase(log log.Logger) ([]string, error) {
	var databaseOptions = map[int]string{
		1: "PostgreSQL",
		2: "MySQL",
		3: "SQL Server",
		4: "MongoDB",
		5: "Redis",
	}

	for i := 1; i <= len(databaseOptions); i++ {
		log.InfoPrefixf(">>>>", " [%d] %s\n", i, databaseOptions[i])
	}

	// Move cursor UP so we can put the prompt above the options.
	// Print len(options) lines, +1 to place the prompt above the first option.
	log.Infof("\033[%dA", len(databaseOptions)+1)

	// Clear the line and print prompt where the cursor currently is
	// \033[K clears from cursor to end-of-line.
	log.InfoPrefix(">>>>", " \033[KSelect one or more databases (use commas, e.g. 1,3): ")

	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	choices := strings.Split(strings.TrimSpace(text), ",")

	// Move cursor DOWN to below the options so subsequent prints don't overwrite them.
	// Move down len(options) lines to end up after the list.
	log.Infof("\033[%dB", len(databaseOptions))
	log.Infoln("")

	return choices, nil
}

func createCompose(app Application, dbName string) error {
	if err := createGenericCompose(app, dbName); err != nil {
		return err
	}

	app.docker.volumes[dbName] = struct{}{}
	return nil
}

// hasDatabase checks to see if the user want or not a database in their docker-compose.
func hasDatabase(ctx context.Context, log log.Logger) (bool, error) {
	log.InfoPrefix(">>", " Do you want a database on your docker-compose? (y/n) ")

	ans, err := scanLine(ctx)
	if err != nil {
		return false, err
	}

	ans = strings.ToLower(strings.TrimSpace(ans))
	return ans == "y", nil
}

func createGenericCompose(app Application, serviceName string) error {
	if err := appendCompose(app.projectName, serviceName, nil); err != nil {
		return err
	}

	app.docker.dependsOn[serviceName] = struct{}{}
	return nil
}
