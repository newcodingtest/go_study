package rabbit

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func StartRabbitMQConsumer() {
	conn, err := amqp.Dial("amqp://guest:guest@10.102.0.1:5672/hw.uam")
	if err != nil {
		log.Fatalf("RabbitMQ 연결 실패: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("채널 열기 실패: %v", err)
	}
	defer ch.Close()

	// prefetch count 설정 (한 번에 처리할 메시지 수)
	err = ch.Qos(
		1,     // prefetch count
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		log.Fatalf("Qos 설정 실패: %v", err)
	}

	msgs, err := ch.Consume(
		"q.esi.rcv", // queue
		"",          // consumer
		false,       // auto-ack (수동 ack)
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		log.Fatalf("Consumer 등록 실패: %v", err)
	}

	log.Println("RabbitMQ Consumer 시작됨. 메시지 대기 중...")

	for msg := range msgs {
		log.Printf("메시지 수신: %s", msg.Body)

		if err := processMessage(msg.Body); err != nil {
			log.Printf("메시지 처리 오류: %v, 메시지: %s", err, msg.Body)
			// Nack: requeue=false -> DLX로 이동, requeue=true -> 다시 큐에 넣음
			msg.Nack(false, false) // multiple=false, requeue=false (DLX 처리)
			// msg.Nack(false, true) // requeue=true (다시 큐에 넣음)
		} else {
			msg.Ack(false)
		}
	}
}

func processMessage(body []byte) error {
	// 메시지 처리 로직 구현
	log.Printf("메시지 처리 중: %s", string(body))

	// TODO: 실제 비즈니스 로직 추가
	// 에러 발생 시 예시:
	// if someCondition {
	//     return fmt.Errorf("처리 실패: %s", reason)
	// }

	return nil
}
