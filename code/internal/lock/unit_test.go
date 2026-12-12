package lock

import (
	"testing"
	"time"

	"github.com/source-build/go-fit"
	clientv3 "go.etcd.io/etcd/client/v3"
)

func TestDCSDistributedLock(t *testing.T) {
	if err := fit.NewEtcd(clientv3.Config{
		Endpoints: []string{"127.0.0.1:2379"},
	}); err != nil {
		t.Skip("无法初始化etcd客户端，跳过分布式锁测试")
		return
	}

	client := fit.EtcdV3Client
	if client == nil {
		t.Skip("etcd客户端未初始化，跳过分布式锁测试")
		return
	}

	t.Run("BasicLockUnlock", func(t *testing.T) {
		lock := NewDCSLock(client)

		err := lock.Lock("basic_test")
		if err != nil {
			t.Errorf("获取锁失败: %v", err)
			return
		}

		err = lock.Unlock()
		if err != nil {
			t.Errorf("释放锁失败: %v", err)
		}

		t.Log("✅ 基本锁获取和释放测试通过")
	})

	t.Run("MutexProperty", func(t *testing.T) {
		lock1 := NewDCSLock(client)
		lock2 := NewDCSLock(client)

		t.Log("🔒 第一个锁尝试获取锁 'mutex_test'...")
		err1 := lock1.Lock("mutex_test")
		if err1 != nil {
			t.Errorf("❌ 第一个锁获取失败: %v", err1)
			return
		}
		t.Log("✅ 第一个锁成功获取锁 'mutex_test'")
		defer lock1.Unlock()

		t.Log("🔒 第二个锁尝试获取相同的锁 'mutex_test'（应该失败）...")
		err2 := lock2.Lock("mutex_test")
		if err2 == nil {
			t.Error("❌ 第二个锁获取相同键不应该成功！互斥性失效！")
			lock2.Unlock()
		} else {
			t.Logf("✅ 第二个锁获取失败（符合预期）: %s", err2.Error())
			if err2.Error() != "重试后仍无法获取锁" {
				t.Errorf("❌ 错误信息不正确: %s", err2.Error())
			}
		}

		t.Log("🔓 释放第一个锁...")
		lock1.Unlock()

		t.Log("🔒 第二个锁再次尝试获取锁 'mutex_test'（第一个锁已释放，应该成功）...")
		err3 := lock2.Lock("mutex_test")
		if err3 != nil {
			t.Errorf("❌ 第一个锁释放后，第二个锁应该能获取成功: %v", err3)
		} else {
			t.Log("✅ 第一个锁释放后，第二个锁成功获取锁")
			lock2.Unlock()
		}

		t.Log("✅ 分布式锁互斥性测试通过 - 验证了锁的获取、失败和释放过程")
	})

	t.Run("KeyIndependence", func(t *testing.T) {
		lock1 := NewDCSLock(client)
		lock2 := NewDCSLock(client)

		err1 := lock1.Lock("resource1")
		err2 := lock2.Lock("resource2")

		if err1 != nil {
			t.Errorf("锁1获取resource1失败: %v", err1)
		}
		if err2 != nil {
			t.Errorf("锁2获取resource2失败: %v", err2)
		}

		if err1 == nil {
			lock1.Unlock()
		}
		if err2 == nil {
			lock2.Unlock()
		}

		t.Log("✅ 不同键的独立性测试通过")
	})

	t.Run("DoubleLockError", func(t *testing.T) {
		lock := NewDCSLock(client)

		err1 := lock.Lock("double_test")
		if err1 != nil {
			t.Errorf("第一次获取锁失败: %v", err1)
			return
		}
		defer lock.Unlock()

		err2 := lock.Lock("double_test")
		if err2 == nil {
			t.Error("重复获取锁应该失败")
		} else if err2.Error() != "锁已被获取" {
			t.Errorf("错误信息不正确: %s", err2.Error())
		}

		t.Log("✅ 重复获取锁错误处理测试通过")
	})

	t.Run("UnlockError", func(t *testing.T) {
		lock := NewDCSLock(client)

		err := lock.Unlock()
		if err == nil {
			t.Error("释放未持有的锁应该失败")
		} else if err.Error() != "锁未被获取" {
			t.Errorf("错误信息不正确: %s", err.Error())
		}

		t.Log("✅ 释放未持有锁错误处理测试通过")
	})

	t.Run("LockTimeout", func(t *testing.T) {
		orderID := "order_timeout_test"
		lock := NewDCSLock(client)
		lock.SetMaxHoldTime(3 * time.Second)

		t.Log("🔒 尝试获取锁（3秒后自动超时释放）...")
		err := lock.Lock(orderID)
		if err != nil {
			t.Errorf("获取锁失败: %v", err)
			return
		}

		t.Logf("✅ 成功获取锁，将在3秒后自动释放")

		time.Sleep(4 * time.Second)

		err = lock.Unlock()
		if err == nil {
			t.Errorf("手动释放失败（应该已经自动释放）")
		} else {
			t.Logf("✅ 锁已自动超时释放: %s", err.Error())
		}

		t.Log("🔒 锁已超时释放，尝试重新获取...")
		err2 := lock.Lock(orderID)
		if err2 != nil {
			t.Errorf("超时释放后重新获取失败: %v", err2)
			return
		}

		t.Log("✅ 超时释放后重新获取锁成功")
		lock.Unlock()

		t.Log("✅ 锁超时测试通过")
	})

	t.Run("LockHoldTime", func(t *testing.T) {
		orderID := "hold_time_test"
		lock := NewDCSLock(client)
		lock.SetMaxHoldTime(3 * time.Second)

		err := lock.Lock(orderID)
		if err != nil {
			t.Errorf("获取锁失败: %v", err)
			return
		}

		time.Sleep(1 * time.Second)
		holdTime1 := lock.GetLockTime()
		t.Logf("🕙️ 持有1秒后: %v", holdTime1)

		time.Sleep(1 * time.Second)
		holdTime2 := lock.GetLockTime()
		t.Logf("🕙️ 持有2秒后: %v", holdTime2)

		t.Log("⏰ 等待锁自动超时释放...")
		time.Sleep(4 * time.Second)

		err = lock.Unlock()
		if err == nil {
			t.Errorf("应该超时自动释放，但没有")
		} else {
			t.Logf("✅ 锁已自动超时释放: %s", err.Error())
		}

		t.Log("✅ 锁持有时间测试通过")
	})

	t.Run("RealWorldScenario", func(t *testing.T) {
		orderID := "order_12345"
		lock := NewDCSLock(client)

		err := lock.Lock(orderID)
		if err != nil {
			t.Errorf("获取订单锁失败: %v", err)
			return
		}
		defer lock.Unlock()

		t.Logf("✅ 成功获取订单 %s 的处理锁", orderID)

		time.Sleep(100 * time.Millisecond)

		t.Log("✅ 真实使用场景测试通过")
	})

	t.Log("🎉 所有分布式锁测试通过！")
}
