package main

import (
	"context"
	"encoding/json"
	"errors"
		"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"
)

const (
	writeWait             = 10 * time.Second
	pongWait               = 60 * time.Second
	pingPeriod             = (pongWait * 9) / 10
	maxMessageSize         = 4 * 1024
	sendBufferSize         = 64
	maxHistory             = 50
	maxMessagesPerWindow   = 8
	messageWindow          = 5 * time.Second
