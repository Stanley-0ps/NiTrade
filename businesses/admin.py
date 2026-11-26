
from django.contrib import admin
from .models import Category, Business


@admin.register(Category)
class CategoryAdmin(admin.ModelAdmin):
    list_display = ('name',)
    search_fields = ('name',)
    ordering = ('name',)


@admin.register(Business)
class BusinessAdmin(admin.ModelAdmin):
    list_display = (
        'name',
        'owner',
        'category',
        'phone',
        'is_verified',
        'is_active',
        'created_at',
    )

    list_filter = (
        'category',
        'is_verified',
        'is_active',
    )

    search_fields = (
        'name',
        'address',
        'phone',
        'owner__username',
    )

    list_editable = ('is_verified', 'is_active')
    readonly_fields = ('created_at', 'updated_at')
