// Command finance-backfill settles historical orders/rides/parcels into the finance journal.
// Default is a dry run; pass -apply to write. Reads DB_* env vars (same as the API).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/kazi/delivery-platform/internal/modules/finance"
)

func main() {
	apply := flag.Bool("apply", false, "write the journal entries (default: dry run)")
	recon := flag.Bool("recon", false, "run the reconciliation over the last 365 days and print the result")
	flag.Parse()
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatal("db connect failed")
	}
	ctx := context.Background()
	if *recon {
		rep, err := finance.Reconcile(ctx, db, 365)
		if err != nil {
			log.Fatal(err)
		}
		b, _ := json.MarshalIndent(map[string]any{"issue_count": rep.IssueCount, "issues": func() []finance.ReconIssue {
			o := []finance.ReconIssue{}
			for _, i := range rep.Issues {
				if i.Severity != finance.SevInfo {
					o = append(o, i)
				}
			}
			return o
		}()}, "", "  ")
		fmt.Println(string(b))
		return
	}
	if !*apply {
		plan, err := finance.BackfillDryRun(ctx, db, 0)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("DRY RUN orders=%d rides=%d parcels=%d gov=%d commission=%d\n", plan.Orders, plan.Rides, plan.Parcels, plan.TotalGOV, plan.TotalComm)
		return
	}
	res, err := finance.BackfillApply(ctx, db)
	b, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(b))
	if err != nil {
		log.Fatal(err)
	}
}
