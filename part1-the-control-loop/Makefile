IMAGE ?= configmap-controller:latest
NAMESPACE ?= default
KUBECONFIG ?= $(HOME)/.kube/config

.PHONY: build run docker deploy undeploy tidy clean

build:
	go build -o bin/configmap-controller ./cmd/configmap-controller

run:
	go run ./cmd/configmap-controller --kubeconfig=$(KUBECONFIG) --namespace=$(NAMESPACE)

docker:
	docker build -t $(IMAGE) .

deploy:
	kubectl apply -f deploy/manifests.yaml

undeploy:
	kubectl delete -f deploy/manifests.yaml

tidy:
	go mod tidy

clean:
	rm -rf bin/
