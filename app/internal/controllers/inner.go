package controllers

import (
	"beholder/app/internal/constants"
	"beholder/app/internal/models"
	"beholder/app/internal/service"
	"beholder/app/internal/utils"
	beholder "beholder/gen/beholder_inner_v1"
	"context"
	"log"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) RegisterService(_ context.Context, req *beholder.RegisterServiceRequest) (*beholder.Service, error) {
	if _, ok := service.Services.Load(req.GetId()); ok {
		return nil, status.Error(codes.AlreadyExists, "service already exists")
	}

	t := &models.MultiTimer[models.ServiceSignal]{}

	// local function to get the timeout for a signal
	defaultOrOverride := func(signal constants.Signal, override *string) time.Duration {
		if override == nil {
			return constants.GetTimeout(signal)
		}
		duration, err := time.ParseDuration(*override)
		if err != nil {
			defaultDur := constants.GetTimeout(signal)
			log.Println("received invalid duration for signal: ", signal, ", using default: "+defaultDur.String())
			return defaultDur
		}
		return duration
	}

	t.AddSignal(models.ServiceSignal{
		Id:     req.GetId(),
		Signal: constants.STOP,
	}, defaultOrOverride(constants.STOP, req.OverrideStopTimeout))

	t.AddSignal(models.ServiceSignal{
		Id:     req.GetId(),
		Signal: constants.DELETE,
	}, defaultOrOverride(constants.DELETE, req.OverrideDeleteTimeout))

	serv := &models.Service{
		Id:           req.GetId(),
		Timer:        t,
		RegisteredAt: time.Now(),
	}
	service.Services.Store(req.GetId(), serv)
	ch := t.Start()

	go func(timer *models.MultiTimer[models.ServiceSignal], listenCh <-chan models.ServiceSignal) {
		for {
			select {
			case sig := <-listenCh:
				select {
				case service.Signals <- sig:
				case <-timer.StopCh:
					return
				}
			case <-timer.StopCh:
				return
			}
		}
	}(t, ch)

	log.Println("service registered: ", req.GetId())

	return serviceModelToGRPC(serv), nil
}

func (s *Server) StopWatching(_ context.Context, req *beholder.ServiceRequest) (*emptypb.Empty, error) {
	serv, ok := service.Services.Load(req.GetId())
	if !ok || serv == nil {
		return &emptypb.Empty{}, nil
	}

	serv.Timer.Stop()
	service.Services.Delete(req.GetId())

	log.Println("service unregistered: ", req.GetId())

	return &emptypb.Empty{}, nil
}

func (s *Server) ListServices(ctx context.Context, _ *emptypb.Empty) (*beholder.ListServicesResponse, error) {
	services := make([]*beholder.Service, 0)

	service.Services.Range(func(key string, value *models.Service) bool {
		services = append(services, serviceModelToGRPC(value))
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	})

	if err := utils.HandleCtxError(ctx); err != nil {
		return nil, err
	}

	return &beholder.ListServicesResponse{
		Services: services,
	}, nil
}

func serviceModelToGRPC(serv *models.Service) *beholder.Service {
	return &beholder.Service{
		Id:           serv.Id,
		RegisteredAt: timestamppb.New(serv.RegisteredAt),
		StopIn:       durationpb.New(serv.GetTimeoutExpiration(constants.STOP).Sub(time.Now())),
		DeleteIn:     durationpb.New(serv.GetTimeoutExpiration(constants.DELETE).Sub(time.Now())),
	}
}
