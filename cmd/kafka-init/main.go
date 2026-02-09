// Package main creates required Kafka topics via the Admin API (all environments).
// Usage: kafka-init [optional: -brokers=host:9092,host2:9092]
// Uses KAFKA_BROKERS from env if -brokers not set. Exits 0 on success.
package main

import (
	"flag"
	"log"
	"os"
	"strings"
	"time"

	"github.com/IBM/sarama"

	"github.com/promeys/promeys-go/internal/platform/config"
	"github.com/promeys/promeys-go/internal/platform/kafka"
)

func main() {
	brokersFlag := flag.String("brokers", "", "Comma-separated broker list (overrides KAFKA_BROKERS)")
	flag.Parse()

	brokers := strings.Split(strings.TrimSpace(*brokersFlag), ",")
	if *brokersFlag == "" {
		cfg, err := config.Load()
		if err != nil {
			log.Fatalf("load config: %v", err)
		}
		brokers = cfg.Kafka.Brokers
	}
	if len(brokers) == 0 || (len(brokers) == 1 && brokers[0] == "") {
		log.Fatal("no brokers: set KAFKA_BROKERS or use -brokers")
	}

	saramaCfg := sarama.NewConfig()
	saramaCfg.Version = sarama.V2_8_0_0
	var admin sarama.ClusterAdmin
	for attempt := 0; attempt < 30; attempt++ {
		var err error
		admin, err = sarama.NewClusterAdmin(brokers, saramaCfg)
		if err == nil {
			break
		}
		if attempt == 29 {
			log.Fatalf("create cluster admin after 30 attempts: %v", err)
		}
		log.Printf("waiting for Kafka (%s): %v; retry in 2s", brokers, err)
		time.Sleep(2 * time.Second)
	}
	defer admin.Close()

	topics := kafka.TopicsForBootstrap()
	log.Printf("creating %d topics (brokers=%s)", len(topics), brokers)

	for _, name := range topics {
		err := admin.CreateTopic(name, &sarama.TopicDetail{
			NumPartitions:     1,
			ReplicationFactor: 1,
		}, false)
		if err != nil {
			if isAlreadyExists(err) {
				log.Printf("  skip (exists): %s", name)
				continue
			}
			log.Printf("  create %s: %v", name, err)
			os.Exit(1)
		}
		log.Printf("  created: %s", name)
	}
	log.Println("done.")
}

func isAlreadyExists(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "already exists") ||
		strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "topic_already_exists")
}
