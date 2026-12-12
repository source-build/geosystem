package cryptoutil

import (
	"fmt"
	"log"
)

func ExampleAPI() {
	key := "1234567890123456"
	cipher, err := NewAESCipher(key)
	if err != nil {
		log.Fatal("创建加密器失败:", err)
	}

	plaintext := []byte("Hello, 这是需要加密的敏感数据!")

	fmt.Println("=== 方式一：IV和密文合并 ===")
	encryptedData, err := cipher.CBCEncryptToBase64(plaintext)
	if err != nil {
		log.Fatal("加密失败:", err)
	}
	fmt.Printf("加密结果: %s\n", encryptedData)

	decryptedData, err := cipher.CBCDecryptFromBase64(encryptedData)
	if err != nil {
		log.Fatal("解密失败:", err)
	}
	fmt.Printf("解密结果: %s\n", string(decryptedData))

	fmt.Println("\n=== 方式二：IV和密文分开存储 ===")
	ciphertextB64, ivB64, err := cipher.CBCEncryptSeparateBase64(plaintext)
	if err != nil {
		log.Fatal("加密失败:", err)
	}
	fmt.Printf("密文: %s\n", ciphertextB64)
	fmt.Printf("IV: %s\n", ivB64)

	decryptedData2, err := cipher.CBCDecryptSeparateBase64(ciphertextB64, ivB64)
	if err != nil {
		log.Fatal("解密失败:", err)
	}
	fmt.Printf("解密结果: %s\n", string(decryptedData2))

	fmt.Println("\n=== 方式三：原始字节数据 ===")
	result, err := cipher.CBCEncrypt(plaintext)
	if err != nil {
		log.Fatal("加密失败:", err)
	}
	fmt.Printf("密文长度: %d 字节\n", len(result.Ciphertext))
	fmt.Printf("IV长度: %d 字节\n", len(result.IV))

	decryptedData3, err := cipher.CBCDecrypt(result.Ciphertext, result.IV)
	if err != nil {
		log.Fatal("解密失败:", err)
	}
	fmt.Printf("解密结果: %s\n", string(decryptedData3))
}
